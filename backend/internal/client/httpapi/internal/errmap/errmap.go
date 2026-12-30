// Package errmap maps client errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrAPINotFound, Status: http.StatusNotFound, Code: "UAP001", Message: "指定された API はありません。"},
	{Err: app.ErrNotAllowedRegisterAPI, Status: http.StatusForbidden, Code: "UAP002", Message: "このアプリに API を作る権限がありません。"},
	{Err: app.ErrNotAllowedChangeAPI, Status: http.StatusForbidden, Code: "UAP004", Message: "この API を変える権限がありません。"},
	{Err: domain.ErrVersionConflict, Status: http.StatusConflict, Code: "UAP005", Message: "API がほかの操作で先に変わりました。読み直してから変えてください。"},
	{Err: domain.ErrIdentifierImmutable, Status: http.StatusConflict, Code: "UAP006", Message: "API の識別子は変えられません。"},
	{Err: domain.ErrSelfAPIImmutable, Status: http.StatusConflict, Code: "UAP007", Message: "認証アプリ自身の API は変えられません。"},
	{Err: domain.ErrAppHasAPI, Status: http.StatusConflict, Code: "UAP008", Message: "このアプリには、もう API があります。"},
	{Err: domain.ErrScopeInUse, Status: http.StatusConflict, Code: "UAP009", Message: "許可か申し込みのあるスコープは消せません。先に取り消してください。"},

	{Err: app.ErrNotAllowedApproveTokenGrantReceiver, Status: http.StatusForbidden, Code: "UAP010", Message: "一時トークンの受け手を承認したり、外したりする権限がありません。"},

	{Err: domain.ErrGrantNotFound, Status: http.StatusNotFound, Code: "UAG001", Message: "指定された許可はありません。"},
	{Err: domain.ErrNoSuchScope, Status: http.StatusNotFound, Code: "UAG002", Message: "API に、指定されたスコープはありません。"},
	{Err: app.ErrNotAllowedReadGrants, Status: http.StatusForbidden, Code: "UAG003", Message: "この許可の一覧を見る権限がありません。"},
	{Err: app.ErrNotAllowedRequestGrant, Status: http.StatusForbidden, Code: "UAG004", Message: "このアプリで申し込む権限がありません。"},
	{Err: app.ErrNotAllowedDecideGrant, Status: http.StatusForbidden, Code: "UAG005", Message: "この申し込みを許すか断る権限がありません。"},
	{Err: app.ErrNotAllowedRevokeGrant, Status: http.StatusForbidden, Code: "UAG006", Message: "この許可を取り消す権限がありません。"},
	{Err: domain.ErrOwnAPI, Status: http.StatusConflict, Code: "UAG007", Message: "アプリ自身の API には申し込めません。"},
	{Err: domain.ErrNotRequested, Status: http.StatusConflict, Code: "UAG008", Message: "許した申し込みは断れません。取り消してください。"},
	{Err: domain.ErrDuplicateGrant, Status: http.StatusConflict, Code: "UAG009", Message: "同じ申し込みがほかの操作と重なりました。読み直してください。"},

	{Err: domain.ErrAppNotFound, Status: http.StatusNotFound, Code: "UCA001", Message: "指定されたアプリはありません。"},
	{Err: app.ErrNotAllowedReadApp, Status: http.StatusForbidden, Code: "UCA002", Message: "このアプリを見る権限がありません。"},
	{Err: app.ErrNotAllowedChangeApp, Status: http.StatusForbidden, Code: "UCA003", Message: "このアプリを変える権限がありません。"},
	{Err: domain.ErrAppVersionConflict, Status: http.StatusConflict, Code: "UCA004", Message: "アプリがほかの操作で先に変わりました。読み直してから変えてください。"},
	{Err: app.ErrAccountNotFound, Status: http.StatusNotFound, Code: "UCA005", Message: "足すユーザーがいないか、無効です。"},
	{Err: domain.ErrNotOwner, Status: http.StatusNotFound, Code: "UCA006", Message: "指定されたユーザーは、アプリの持ち主ではありません。"},
	{Err: domain.ErrLastOwner, Status: http.StatusConflict, Code: "UCA007", Message: "最後の持ち主は外せません。先にほかの人を持ち主にしてください。"},
	{Err: app.ErrNoActiveOwnerLeft, Status: http.StatusConflict, Code: "UCA008", Message: "有効な持ち主がいなくなるため外せません。先にほかの人を持ち主にしてください。"},

	{Err: domain.ErrSSONotFound, Status: http.StatusNotFound, Code: "UCS001", Message: "このアプリには SSO の設定がありません。"},
	{Err: app.ErrNotAllowedChangeSSO, Status: http.StatusForbidden, Code: "UCS002", Message: "このアプリの SSO の設定を変える権限がありません。"},
	{Err: domain.ErrSSOVersionConflict, Status: http.StatusConflict, Code: "UCS003", Message: "SSO の設定がほかの操作で先に変わりました。読み直してから変えてください。"},
	{Err: domain.ErrAppHasSSO, Status: http.StatusConflict, Code: "UCS004", Message: "このアプリには、もう SSO の設定があります。"},
	{Err: domain.ErrHTTPRedirectForPublic, Status: http.StatusBadRequest, Code: "UCS005", Message: "public のアプリの戻り先は https にしてください。"},
	{Err: domain.ErrClientSecretNotFound, Status: http.StatusNotFound, Code: "UCS006", Message: "指定された client_secret はありません。"},
	{Err: domain.ErrPublicClientSecret, Status: http.StatusConflict, Code: "UCS007", Message: "public のアプリは client_secret を持てません。"},
	{Err: domain.ErrTooManyClientSecrets, Status: http.StatusConflict, Code: "UCS008", Message: "期限の切れていない client_secret は 5 つまでです。使っていないものを消してください。"},

	{Err: app.ErrNotAllowedStopApp, Status: http.StatusForbidden, Code: "UCA009", Message: "アプリを止めたり、再開したりする権限がありません。"},
	{Err: domain.ErrApprovalRequestNotFound, Status: http.StatusNotFound, Code: "UAR001", Message: "その申し込みはありません。もう決まったか、新しい申し込みに変わりました。"},
	{Err: app.ErrNotAllowedApproveApp, Status: http.StatusForbidden, Code: "UAR002", Message: "アプリを承認する権限がありません。"},
	{Err: domain.ErrApprovalRequestRejected, Status: http.StatusConflict, Code: "UAR003", Message: "この申し込みは、もう断られています。"},
	{Err: domain.ErrApprovalRequestExpired, Status: http.StatusConflict, Code: "UAR004", Message: "この申し込みは期限が切れました。申し込み直してください。"},
	{Err: domain.ErrNotApproved, Status: http.StatusConflict, Code: "UAR005", Message: "このアプリは承認されていません。"},
	{Err: app.ErrNotAllowedRequestApproval, Status: http.StatusForbidden, Code: "UAR006", Message: "承認を申し込めるのは、アプリの持ち主だけです。"},
	{Err: app.ErrNotAllowedReadApprovalRequests, Status: http.StatusForbidden, Code: "UAR007", Message: "承認の申し込みの一覧を見る権限がありません。"},
	{Err: domain.ErrKeyAlreadyApproved, Status: http.StatusConflict, Code: "UAR008", Message: "この鍵は、もう承認されています。鍵を入れ替えるなら、先にアプリで新しい鍵を作ってください。"},
	{Err: app.ErrAppKeyNotFetched, Status: http.StatusConflict, Code: "UAR009", Message: "アプリの URL の下の " + domain.AppKeyPath + " から、公開鍵を取れませんでした。アプリが動いていて鍵を作ってあるか、アプリの URL が合っているか確かめてください。"},
	{Err: app.ErrPastedKeyOfAppWithURL, Status: http.StatusConflict, Code: "UAR010", Message: "URL のあるアプリでは、公開鍵を貼れません。認証アプリがアプリの URL から取ります。"},
}

// oauthErrors are the errors of the endpoints an app calls without signing in, in the form of
// RFC 6749 §5.2 instead of Problem Details. The RFC allows only ASCII in a description, without
// double quotes and backslashes: standard clients fail on others.
var oauthErrors = []struct {
	err         error
	status      int
	code        string
	description string
}{
	{domain.ErrAppNotFound, http.StatusUnauthorized, "invalid_client", "No app has this client_id."},
	{app.ErrInvalidClientAssertion, http.StatusUnauthorized, "invalid_client", "The client_assertion could not be verified."},
}

// WriteOAuth answers an error of the endpoints an app calls without signing in; 500 for unmapped errors.
func WriteOAuth(c *gin.Context, err error) {
	c.Header("Cache-Control", "no-store")
	for _, e := range oauthErrors {
		if errors.Is(err, e.err) {
			c.JSON(e.status, gin.H{"error": e.code, "error_description": e.description})
			return
		}
	}
	httpx.WriteError(c, err, nil)
}

// WriteOAuthRequestError answers a request that misses or misnames a parameter (RFC 6749 §5.2).
// description is ASCII, as in oauthErrors.
func WriteOAuthRequestError(c *gin.Context, description string) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "error_description": description})
}

// Write responds 400 for input errors and 500 for unmapped errors.
func Write(c *gin.Context, err error) {
	var invalid *validation.Error
	if errors.As(err, &invalid) {
		httpx.WriteInputErrors(c, inputErrors(invalid))
		return
	}
	httpx.WriteError(c, err, errorCodes)
}

func inputErrors(invalid *validation.Error) []httpx.InputError {
	errs := make([]httpx.InputError, 0, len(invalid.Fields))
	for _, field := range invalid.Fields {
		e := httpx.InputError{In: "body", Field: field.Field}
		switch field.Kind {
		case validation.KindTooShort:
			e.Code, e.Message = httpx.InputTooShort, "入力してください。"
			if lists[field.Field] {
				e.Message = "1 つ以上入れてください。"
			}
			if field.Field == "expires_in_days" {
				e.Message = strconv.Itoa(field.Min) + " 日以上にしてください。"
			}
		case validation.KindTooLong:
			e.Code, e.Message = httpx.InputTooLong, strconv.Itoa(field.Max)+" 文字までにしてください。"
			if lists[field.Field] {
				e.Message = strconv.Itoa(field.Max) + " 個までにしてください。"
			}
			if field.Field == "expires_in_days" {
				e.Message = strconv.Itoa(field.Max) + " 日までにしてください。"
			}
		case validation.KindDuplicate:
			e.Code, e.Message = httpx.InputDuplicate, "同じ名前のスコープがあります。"
			if isRedirectURI(field.Field) {
				e.Message = "同じ URL があります。"
			}
			if strings.HasPrefix(field.Field, "authorization_details_types.") {
				e.Message = "同じ名前があります。"
			}
		default:
			e.Code, e.Message = httpx.InputInvalidFormat, formatMessage(field.Field)
		}
		errs = append(errs, e)
	}
	return errs
}

// lists are the fields whose length is a count.
var lists = map[string]bool{"scopes": true, "redirect_uris": true, "post_logout_redirect_uris": true, "authorization_details_types": true}

func isRedirectURI(field string) bool {
	return strings.HasPrefix(field, "redirect_uris.") || strings.HasPrefix(field, "post_logout_redirect_uris.")
}

func formatMessage(field string) string {
	if strings.HasSuffix(field, ".grant_policy") {
		return "after_approval か on_request にしてください。"
	}
	if isRedirectURI(field) {
		return "https:// か http:// で始まる URL にしてください。ユーザー名とフラグメント（#）は付けません。"
	}
	switch field {
	case "repository_url":
		return "https:// か http:// で始まる URL にしてください。ユーザー名は付けません。"
	case "public_key":
		return "アプリが表示した公開鍵（JWK）を、そのまま貼ってください。秘密の鍵は貼れません。"
	case "url":
		return "https:// で始まる URL にしてください。ユーザー名・?・# は付けません。"
	case "api_id":
		return "API の ID ではありません。"
	case "mode":
		return "delegated か system_user にしてください。"
	case "client_type":
		return "confidential か public にしてください。"
	default: // the scope names (ADR-025 §3) and the types of authorization_details
		return "英小文字で始め、英小文字・数字・_ . - : だけにしてください。"
	}
}
