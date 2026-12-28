package main

import (
	"context"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	orgapp "github.com/IT-TEPPEN/auth/internal/organization/app"
	orghttp "github.com/IT-TEPPEN/auth/internal/organization/httpapi"
	orginfra "github.com/IT-TEPPEN/auth/internal/organization/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// organizationUsecases are the organization use cases: those the HTTP API runs, and those only other
// contexts call through the adapters below.
type organizationUsecases struct {
	httpUsecases                           orghttp.Usecases
	checkOrganizationExistsInternalUsecase *orgapp.CheckOrganizationExistsInternalUsecase
	getOrganizationNamesInternalUsecase    *orgapp.GetOrganizationNamesInternalUsecase
	listOrganizationNamesInternalUsecase   *orgapp.ListOrganizationNamesInternalUsecase
}

func newOrganizationUsecases(db *database.DB, auditLog audit.Log, members orgapp.MemberReaderPort) organizationUsecases {
	repository := orginfra.NewPostgresOrganizationRepository(db, auditLog)
	nameHistory := orginfra.NewPostgresNameHistory(db)
	return organizationUsecases{
		httpUsecases: orghttp.Usecases{
			ListOrganizationsUsecase: orgapp.NewListOrganizationsUsecase(orgapp.ListOrganizationsDeps{
				OrganizationRepository: repository,
			}),
			GetOrganizationUsecase: orgapp.NewGetOrganizationUsecase(orgapp.GetOrganizationDeps{
				OrganizationRepository: repository, MemberReaderPort: members,
			}),
			ListParentOrganizationsUsecase: orgapp.NewListParentOrganizationsUsecase(orgapp.ListParentOrganizationsDeps{
				OrganizationRepository: repository,
			}),
			ListChildOrganizationsUsecase: orgapp.NewListChildOrganizationsUsecase(orgapp.ListChildOrganizationsDeps{
				OrganizationRepository: repository,
			}),
			AddOrganizationUsecase: orgapp.NewAddOrganizationUsecase(orgapp.AddOrganizationDeps{
				OrganizationRepository: repository,
			}),
			RemoveOrganizationUsecase: orgapp.NewRemoveOrganizationUsecase(orgapp.RemoveOrganizationDeps{
				OrganizationRepository: repository,
			}),
		},
		checkOrganizationExistsInternalUsecase: orgapp.NewCheckOrganizationExistsInternalUsecase(orgapp.CheckOrganizationExistsInternalDeps{
			OrganizationRepository: repository,
		}),
		getOrganizationNamesInternalUsecase: orgapp.NewGetOrganizationNamesInternalUsecase(orgapp.GetOrganizationNamesInternalDeps{
			OrganizationRepository: repository, NameHistoryPort: nameHistory,
		}),
		listOrganizationNamesInternalUsecase: orgapp.NewListOrganizationNamesInternalUsecase(orgapp.ListOrganizationNamesInternalDeps{
			NameHistoryPort: nameHistory,
		}),
	}
}

// organizationDirectory implements account's OrganizationDirectory port with the organization use cases.
type organizationDirectory struct {
	checkOrganizationExistsInternalUsecase *orgapp.CheckOrganizationExistsInternalUsecase
	listOrganizationNamesInternalUsecase   *orgapp.ListOrganizationNamesInternalUsecase
}

func (d organizationDirectory) Exists(ctx context.Context, id int64) (bool, error) {
	output, err := d.checkOrganizationExistsInternalUsecase.Run(ctx, orgapp.CheckOrganizationExistsInternalInput{OrganizationID: id})
	return output.Exists, err
}

func (d organizationDirectory) NamesOf(ctx context.Context, ids []int64) (map[int64]string, error) {
	output, err := d.listOrganizationNamesInternalUsecase.Run(ctx, orgapp.ListOrganizationNamesInternalInput{OrganizationIDs: ids})
	return output.NamesByID, err
}

// memberReader implements organization's MemberReader port with the account use cases.
// listUsersUsecase is set after both contexts' use cases exist, because each one uses the other.
type memberReader struct{ listUsersUsecase *accountapp.ListUsersUsecase }

// An organization's detail lists every member, the startup admin included.
func (r *memberReader) Members(ctx context.Context, organizationID int64) ([]orgapp.Member, error) {
	output, err := r.listUsersUsecase.Run(ctx, accountapp.ListUsersInput{OrganizationID: &organizationID, IncludeAdmin: true})
	if err != nil {
		return nil, err
	}
	members := make([]orgapp.Member, 0, len(output.Users))
	for _, u := range output.Users {
		p := u.Account.Profile()
		m := orgapp.Member{
			ID: u.Account.ID().Int64(), EmployeeNum: p.EmployeeNum().String(),
			LastName: p.LastName().String(), FirstName: p.FirstName().String(),
		}
		if phs := p.PhsNumber(); phs != nil {
			v := phs.String()
			m.PhsNumber = &v
		}
		members = append(members, m)
	}
	return members, nil
}
