// Package oidcserver is the OIDC protocol entry (ADR-010 §5): zitadel/oidc's op.Server parses and
// routes the requests; the decisions stay in the session app and domain.
package oidcserver

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// The paths of ADR-010 §4, relative to the issuer. The discovery document is at oidc.DiscoveryEndpoint.
const (
	AuthorizationPath = "/oauth2/authorize"
	TokenPath         = "/oauth2/token"
	IntrospectionPath = "/oauth2/introspect"
	UserinfoPath      = "/oauth2/userinfo"
	EndSessionPath    = "/oauth2/logout"
	JWKSPath          = "/.well-known/jwks.json"
	DiscoveryPath     = oidc.DiscoveryEndpoint
)

// publicCache: other applications cache the JWKS for an hour, and a new key is published a day
// before it signs (ADR-021 §3). The discovery document changes no more often.
const publicCache = "public, max-age=3600"

type Usecases struct {
	IssueSystemUserTokenUsecase *app.IssueSystemUserTokenUsecase
	GetStandardJWKSUsecase      *app.GetStandardJWKSUsecase
	FindClientUsecase           *app.FindClientUsecase
	StartAuthorizationUsecase   *app.StartAuthorizationUsecase
	ResumeAuthorizationUsecase  *app.ResumeAuthorizationUsecase
	// These four are nil while OIDC_ENABLED=false: the token endpoint then serves system users alone.
	ExchangeAuthorizationCodeUsecase *app.ExchangeAuthorizationCodeUsecase
	RefreshUserTokensUsecase         *app.RefreshUserTokensUsecase
	ExchangeAccessTokenUsecase       *app.ExchangeAccessTokenUsecase
	ExchangeReceivedTokenUsecase     *app.ExchangeReceivedTokenUsecase
	// These two are nil while TEMPORARY_TOKENS_ENABLED=false.
	IssueTemporaryTokenUsecase      *app.IssueTemporaryTokenUsecase
	IntrospectTemporaryTokenUsecase *app.IntrospectTemporaryTokenUsecase

	ReadUserInfoUsecase *app.ReadUserInfoUsecase
	EndSessionUsecase   *app.EndSessionUsecase
}

// Server implements what is built so far; every other method answers as unimplemented and has no route.
type Server struct {
	op.UnimplementedServer
	usecases Usecases
	issuer   string
	// allowHTTP: APP_ENV=development or ALLOW_HTTP_URLS (ADR-025 §2).
	allowHTTP bool
	// signInCookie names the cookie of the browser's sign-in, which the screen's routes set.
	signInCookie string
	// routes hands a request to the library, which parses it and calls the methods below. Only
	// the paths registered on gin reach it.
	routes gin.HandlerFunc
}

// issuer is ISSUER_URL, already checked (no trailing slash).
func New(usecases Usecases, issuer string, allowHTTP bool, signInCookie string) *Server {
	s := &Server{usecases: usecases, issuer: issuer, allowHTTP: allowHTTP, signInCookie: signInCookie}
	// CORS stays with platform/httpx, the one place that answers it for every route.
	s.routes = gin.WrapH(op.RegisterServer(s, op.Endpoints{
		Authorization: op.NewEndpoint(AuthorizationPath), JwksURI: op.NewEndpoint(JWKSPath), Token: op.NewEndpoint(TokenPath),
		Introspection: op.NewEndpoint(IntrospectionPath), Userinfo: op.NewEndpoint(UserinfoPath), EndSession: op.NewEndpoint(EndSessionPath),
	}, op.WithServerCORSOptions(nil)))
	return s
}

// wellKnown is the /.well-known group.
func (s *Server) RegisterJWKS(wellKnown *gin.RouterGroup) {
	wellKnown.GET(strings.TrimPrefix(JWKSPath, wellKnownPrefix), s.routes)
}

func (s *Server) RegisterDiscovery(wellKnown *gin.RouterGroup) {
	wellKnown.GET(strings.TrimPrefix(DiscoveryPath, wellKnownPrefix), s.routes)
}

const wellKnownPrefix = "/.well-known"

func (s *Server) Keys(ctx context.Context, _ *op.Request[struct{}]) (*op.Response, error) {
	output, err := s.usecases.GetStandardJWKSUsecase.Run(ctx)
	if err != nil {
		return nil, serverError(ctx, err)
	}
	set := jose.JSONWebKeySet{Keys: make([]jose.JSONWebKey, 0, len(output.Keys))}
	for _, k := range output.Keys {
		set.Keys = append(set.Keys, jose.JSONWebKey{
			Key: k.PublicKey.RSA(), KeyID: k.ID.String(), Algorithm: k.PublicKey.Algorithm(), Use: "sig",
		})
	}
	return cached(set), nil
}

func (s *Server) Discovery(context.Context, *op.Request[struct{}]) (*op.Response, error) {
	configuration := &oidc.DiscoveryConfiguration{
		Issuer:                                     s.issuer,
		AuthorizationEndpoint:                      s.issuer + AuthorizationPath,
		TokenEndpoint:                              s.issuer + TokenPath,
		UserinfoEndpoint:                           s.issuer + UserinfoPath,
		EndSessionEndpoint:                         s.issuer + EndSessionPath,
		JwksURI:                                    s.issuer + JWKSPath,
		ScopesSupported:                            domain.SupportedScopes(),
		ResponseTypesSupported:                     []string{string(oidc.ResponseTypeCode)},
		ResponseModesSupported:                     []string{string(oidc.ResponseModeQuery)},
		GrantTypesSupported:                        []oidc.GrantType{oidc.GrantTypeCode, oidc.GrantTypeRefreshToken, oidc.GrantTypeTokenExchange, oidc.GrantTypeBearer},
		SubjectTypesSupported:                      []string{"public"},
		IDTokenSigningAlgValuesSupported:           []string{"RS256"},
		TokenEndpointAuthMethodsSupported:          []oidc.AuthMethod{oidc.AuthMethodBasic, oidc.AuthMethodPost, oidc.AuthMethodPrivateKeyJWT, oidc.AuthMethodNone},
		TokenEndpointAuthSigningAlgValuesSupported: []string{"RS256", "ES256", "EdDSA"},
		ClaimsSupported:                            domain.SupportedClaims(),
		CodeChallengeMethodsSupported:              []oidc.CodeChallengeMethod{oidc.CodeChallengeMethodS256},
	}
	if s.usecases.IntrospectTemporaryTokenUsecase != nil {
		configuration.IntrospectionEndpoint = s.issuer + IntrospectionPath
		configuration.IntrospectionEndpointAuthMethodsSupported = []oidc.AuthMethod{oidc.AuthMethodPrivateKeyJWT}
		configuration.IntrospectionEndpointAuthSigningAlgValuesSupported = configuration.TokenEndpointAuthSigningAlgValuesSupported
	}
	return cached(configuration), nil
}

func cached(data any) *op.Response {
	r := op.NewResponse(data)
	r.Header = http.Header{"Cache-Control": {publicCache}}
	return r
}

// serverError hides err from the answer: the library writes a plain error's text as the
// error_description. err is logged with the request instead.
func serverError(ctx context.Context, err error) error {
	slog.ErrorContext(ctx, "OIDC の要求に答えられません", slog.Any("error", err))
	return op.AsStatusError(oidc.ErrServerError(), http.StatusInternalServerError)
}
