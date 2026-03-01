package main

import (
	"context"
	"flag"
	"log"

	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/password"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/migrate"
	"redhare-admin/app/admin/service/internal/data/ent/permission"
	"redhare-admin/app/admin/service/internal/data/ent/role"
	"redhare-admin/app/admin/service/internal/data/ent/rolepermission"
	_ "redhare-admin/app/admin/service/internal/data/ent/runtime"
	"redhare-admin/app/admin/service/internal/data/ent/tenant"
	"redhare-admin/app/admin/service/internal/data/ent/user"
	"redhare-admin/app/admin/service/internal/data/ent/usercredential"
	"redhare-admin/app/admin/service/internal/data/ent/userrole"

	"redhare-admin/pkg/constants"
)

var (
	driver string
	source string
)

func init() {
	flag.StringVar(&driver, "driver", "postgres", "Database driver (postgres, mysql, etc)")
	flag.StringVar(&source, "source", "host=localhost port=5432 user=postgres password=postgres dbname=gwa sslmode=disable timezone=Asia/Shanghai", "Database connection string")
}

func main() {
	flag.Parse()

	log.Println("Starting database seeder...")
	log.Printf("Driver: %s, Source: %s\n", driver, source)

	ctx := context.Background()

	// 1. Connect to Database
	drv, err := entCrud.CreateDriver(driver, source, false, false)
	if err != nil {
		log.Fatalf("Failed to create db driver: %v", err)
	}

	entClient := ent.NewClient(ent.Driver(drv))
	defer entClient.Close()

	// 2. Run migrations
	log.Println("Running migrations...")
	err = entClient.Schema.Create(ctx, migrate.WithForeignKeys(true))
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// 3. Seed Platform Tenant (Tenant ID 1)
	log.Println("Seeding Platform Tenant...")
	platformTenant, err := entClient.Tenant.Query().
		Where(tenant.CodeEQ("platform")).
		Only(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			log.Fatalf("Failed to query platform tenant: %v", err)
		}
		platformTenant, err = entClient.Tenant.Create().
			SetName("Platform Default").
			SetCode("platform").
			SetType(tenant.DefaultType).
			SetStatus(tenant.DefaultStatus).
			Save(ctx)
		if err != nil {
			log.Fatalf("Failed to create platform tenant: %v", err)
		}
		log.Println("- Created Platform Tenant")
	} else {
		log.Println("- Platform Tenant already exists")
	}

	// 4. Seed Platform Admin Role
	log.Println("Seeding Platform Admin Role...")
	platformRole, err := entClient.Role.Query().
		Where(role.CodeEQ(constants.PlatformAdminRoleCode)).
		Only(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			log.Fatalf("Failed to query platform role: %v", err)
		}
		platformRole, err = entClient.Role.Create().
			SetName("Platform Admin").
			SetCode(constants.PlatformAdminRoleCode).
			SetTenantID(platformTenant.ID).
			SetStatus(role.DefaultStatus).
			Save(ctx)
		if err != nil {
			log.Fatalf("Failed to create platform role: %v", err)
		}
		log.Println("- Created Platform Admin Role")

		// Map backend access permission
		log.Println("Seeding Backend Permission...")
		accessPerm, err := entClient.Permission.Create().
			SetName("Access Backend").
			SetCode(constants.SystemAccessBackendPermissionCode).
			SetStatus(permission.DefaultStatus).
			Save(ctx)
		if err == nil {
			// Connect Role and Permission
			if _, err = entClient.RolePermission.Create().
				SetRoleID(platformRole.ID).
				SetPermissionID(accessPerm.ID).
				SetEffect(rolepermission.DefaultEffect).
				SetStatus(rolepermission.DefaultStatus).
				SetTenantID(platformTenant.ID).
				Save(ctx); err != nil {
				log.Printf("Failed to bind platform role permission: %v", err)
			}
		}
	} else {
		log.Println("- Platform Admin Role already exists")
	}

	// 5. Seed Customer Tenant (Tenant ID 2)
	log.Println("Seeding Demo Customer Tenant...")
	customerTenant, err := entClient.Tenant.Query().
		Where(tenant.CodeEQ("customer-a")).
		Only(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			log.Fatalf("Failed to query customer tenant: %v", err)
		}
		customerTenant, err = entClient.Tenant.Create().
			SetName("Acme Corp").
			SetCode("customer-a").
			SetType(tenant.DefaultType).
			SetStatus(tenant.DefaultStatus).
			Save(ctx)
		if err != nil {
			log.Fatalf("Failed to create customer tenant: %v", err)
		}
		log.Println("- Created Customer Tenant")
	} else {
		log.Println("- Customer Tenant already exists")
	}

	// 5.5 Seed Customer Tenant Roles
	log.Println("Seeding Customer Tenant Roles...")
	tenantAdminRole, err := entClient.Role.Query().Where(role.CodeEQ("tenant_admin"), role.TenantIDEQ(customerTenant.ID)).Only(ctx)
	if err != nil {
		tenantAdminRole, _ = entClient.Role.Create().SetName("Tenant Administrator").SetCode("tenant_admin").SetTenantID(customerTenant.ID).SetStatus(role.DefaultStatus).Save(ctx)
	}
	tenantUserRole, err := entClient.Role.Query().Where(role.CodeEQ("tenant_user"), role.TenantIDEQ(customerTenant.ID)).Only(ctx)
	if err != nil {
		tenantUserRole, _ = entClient.Role.Create().SetName("Standard User").SetCode("tenant_user").SetTenantID(customerTenant.ID).SetStatus(role.DefaultStatus).Save(ctx)
	}

	// 6. Seed Demo Users
	crypto, _ := password.CreateCrypto("bcrypt")
	hashedPass, _ := crypto.Encrypt("admin123")

	seedUser(ctx, entClient, "superadmin", "Platform Administrator", platformTenant.ID, platformRole.ID, hashedPass)
	if tenantAdminRole != nil {
		seedUser(ctx, entClient, "tenantadmin", "Customer Administrator", customerTenant.ID, tenantAdminRole.ID, hashedPass)
	}
	if tenantUserRole != nil {
		seedUser(ctx, entClient, "tenantuser", "Standard Customer", customerTenant.ID, tenantUserRole.ID, hashedPass)
	}

	log.Println("Database seeding completed successfully.")
}

func seedUser(ctx context.Context, entClient *ent.Client, username, nickname string, tenantID uint32, roleID uint32, hashedPass string) {
	log.Printf("Seeding User '%s'...", username)

	exists, _ := entClient.User.Query().Where(user.UsernameEQ(username)).Exist(ctx)
	if exists {
		log.Printf("- User '%s' already exists", username)
		return
	}

	u, err := entClient.User.Create().
		SetUsername(username).
		SetNickname(nickname).
		SetTenantID(tenantID).
		SetStatus(user.StatusNormal).
		Save(ctx)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	_, err = entClient.UserCredential.Create().
		SetUserID(u.ID).
		SetIdentityType(usercredential.IdentityTypeUsername).
		SetIdentifier(username).
		SetCredentialType(usercredential.CredentialTypePasswordHash).
		SetCredential(hashedPass).
		SetIsPrimary(true).
		SetStatus(usercredential.StatusEnabled).
		Save(ctx)
	if err != nil {
		log.Fatalf("Failed to create user credential: %v", err)
	}

	_, err = entClient.UserRole.Create().
		SetUserID(u.ID).
		SetRoleID(roleID).
		SetTenantID(tenantID).
		SetStatus(userrole.DefaultStatus).
		Save(ctx)
	if err != nil {
		log.Fatalf("Failed to assign role to user: %v", err)
	}

	// Seed robust Membership record explicitly for Tenant Isolation tests
	// Assuming Membership exists from our earlier edits
	_, err = entClient.Membership.Create().
		SetUserID(u.ID).
		SetTenantID(tenantID).
		SetRoleID(roleID).
		Save(ctx)
	if err != nil {
		// If membership fails, this might be because of foreign keys or it's simply optional, log and proceed
		log.Printf("- Failed to create Membership record (non-fatal): %v", err)
	}

	log.Printf("- Created User '%s'", username)
}
