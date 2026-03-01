package business

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/data"
)

type testTenantService struct {
	createTenantWithAdminReq *identityV1.CreateTenantWithAdminUserRequest
	lastUpsertTenantID       uint32
	lastUpsertDSN            string
	lastDeleteTenantID       uint32
	reloadCalled             bool
}

// List implements the List method.
func (s *testTenantService) List(context.Context, *paginationV1.PagingRequest) (*identityV1.ListTenantResponse, error) {
	return &identityV1.ListTenantResponse{}, nil
} // Get implements the Get method.
// Get implements the Get method.
func (s *testTenantService) Get(context.Context, *identityV1.GetTenantRequest) (*identityV1.Tenant, error) {
	return &identityV1.Tenant{}, nil
} // Create implements the Create method.
// Create implements the Create method.
func (s *testTenantService) Create(context.Context, *identityV1.CreateTenantRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
} // Update implements the Update method.
// Update implements the Update method.
func (s *testTenantService) Update(context.Context, *identityV1.UpdateTenantRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
} // Delete implements the Delete method.
// Delete implements the Delete method.
func (s *testTenantService) Delete(context.Context, *identityV1.DeleteTenantRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
} // CreateTenantWithAdminUser implements the CreateTenantWithAdminUser method.
// CreateTenantWithAdminUser implements the CreateTenantWithAdminUser method.
func (s *testTenantService) CreateTenantWithAdminUser(_ context.Context, req *identityV1.CreateTenantWithAdminUserRequest) (*emptypb.Empty, error) {
	s.createTenantWithAdminReq = req
	return &emptypb.Empty{}, nil
} // TenantExists implements the TenantExists method.
// TenantExists implements the TenantExists method.
func (s *testTenantService) TenantExists(context.Context, *identityV1.TenantExistsRequest) (*identityV1.TenantExistsResponse, error) {
	return &identityV1.TenantExistsResponse{Exist: false}, nil
}

// ListDatabaseMappings implements the ListDatabaseMappings method.
func (s *testTenantService) ListDatabaseMappings(context.Context) ([]*data.TenantDBMapping, error) {
	return []*data.TenantDBMapping{
		{TenantID: 1001, DSN: "dsn-a"},
	}, nil
}

// GetDatabaseMapping implements the GetDatabaseMapping method.
func (s *testTenantService) GetDatabaseMapping(context.Context, uint32) (*data.TenantDBMapping, error) {
	return &data.TenantDBMapping{TenantID: 1001, DSN: "dsn-a"}, nil
}

// UpsertDatabaseMapping implements the UpsertDatabaseMapping method.
func (s *testTenantService) UpsertDatabaseMapping(_ context.Context, tenantID uint32, dsn string) error {
	s.lastUpsertTenantID = tenantID
	s.lastUpsertDSN = dsn
	return nil
}

// DeleteDatabaseMapping implements the DeleteDatabaseMapping method.
func (s *testTenantService) DeleteDatabaseMapping(_ context.Context, tenantID uint32) error {
	s.lastDeleteTenantID = tenantID
	return nil
}

// ReloadDatabaseMappings implements the ReloadDatabaseMappings method.
func (s *testTenantService) ReloadDatabaseMappings(context.Context) error {
	s.reloadCalled = true
	return nil
}

type testOrgUnitService struct {
	createReq *identityV1.CreateOrgUnitRequest
}

// List implements the List method.
func (s *testOrgUnitService) List(context.Context, *paginationV1.PagingRequest) (*identityV1.ListOrgUnitResponse, error) {
	return &identityV1.ListOrgUnitResponse{}, nil
} // Get implements the Get method.
// Get implements the Get method.
func (s *testOrgUnitService) Get(context.Context, *identityV1.GetOrgUnitRequest) (*identityV1.OrgUnit, error) {
	return &identityV1.OrgUnit{}, nil
} // Create implements the Create method.
// Create implements the Create method.
func (s *testOrgUnitService) Create(_ context.Context, req *identityV1.CreateOrgUnitRequest) (*emptypb.Empty, error) {
	s.createReq = req
	return &emptypb.Empty{}, nil
} // Update implements the Update method.
// Update implements the Update method.
func (s *testOrgUnitService) Update(context.Context, *identityV1.UpdateOrgUnitRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
} // Delete implements the Delete method.
// Delete implements the Delete method.
func (s *testOrgUnitService) Delete(context.Context, *identityV1.DeleteOrgUnitRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// TestHTTPHandler_CreateTenantWithAdminRoute provides functionality for TestHTTPHandler_CreateTenantWithAdminRoute.
func TestHTTPHandler_CreateTenantWithAdminRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	tenantSvc := &testTenantService{}
	h := NewHTTPHandler(nil, nil, nil, tenantSvc)

	r := gin.New()
	api := r.Group("/admin/v1")
	h.RegisterRoutes(api)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/v1/tenants:with-admin",
		strings.NewReader(`{"tenant":{"code":"acme","name":"ACME"},"user":{"username":"admin"},"password":"secret"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if tenantSvc.createTenantWithAdminReq == nil {
		t.Fatal("CreateTenantWithAdminUser was not called")
	}
	if tenantSvc.createTenantWithAdminReq.GetTenant().GetCode() != "acme" {
		t.Fatalf("tenant code = %q, want %q", tenantSvc.createTenantWithAdminReq.GetTenant().GetCode(), "acme")
	}
	if tenantSvc.createTenantWithAdminReq.GetUser().GetUsername() != "admin" {
		t.Fatalf("username = %q, want %q", tenantSvc.createTenantWithAdminReq.GetUser().GetUsername(), "admin")
	}
}

// TestHTTPHandler_CreateOrgUnitRoute provides functionality for TestHTTPHandler_CreateOrgUnitRoute.
// Get implements the Get method.

// Create implements the Create method.

// Update implements the Update method.

// Delete implements the Delete method.

// CreateTenantWithAdminUser implements the CreateTenantWithAdminUser method.

// TenantExists implements the TenantExists method.

// Get implements the Get method.

// Create implements the Create method.

// Update implements the Update method.

// Delete implements the Delete method.

func TestHTTPHandler_CreateOrgUnitRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	orgSvc := &testOrgUnitService{}
	h := NewHTTPHandler(nil, orgSvc, nil, nil)

	r := gin.New()
	api := r.Group("/admin/v1")
	h.RegisterRoutes(api)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/v1/org-units",
		strings.NewReader(`{"data":{"name":"HQ"}}`),
	)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if orgSvc.createReq == nil || orgSvc.createReq.GetData() == nil {
		t.Fatal("Create org-unit request was not forwarded")
	}
	if orgSvc.createReq.GetData().GetName() != "HQ" {
		t.Fatalf("org name = %q, want %q", orgSvc.createReq.GetData().GetName(), "HQ")
	}
}

func TestHTTPHandler_TenantDatabaseRoutes(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	tenantSvc := &testTenantService{}
	h := NewHTTPHandler(nil, nil, nil, tenantSvc)

	r := gin.New()
	api := r.Group("/admin/v1")
	h.RegisterRoutes(api)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/v1/tenants/databases", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", rec.Code, http.StatusOK)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/admin/v1/tenants/1001/database", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d", rec.Code, http.StatusOK)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(
		http.MethodPut,
		"/admin/v1/tenants/1001/database",
		strings.NewReader(`{"dsn":"host=db dbname=tenant_1001"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upsert status = %d, want %d", rec.Code, http.StatusOK)
	}
	if tenantSvc.lastUpsertTenantID != 1001 {
		t.Fatalf("upsert tenant id = %d, want 1001", tenantSvc.lastUpsertTenantID)
	}
	if tenantSvc.lastUpsertDSN != "host=db dbname=tenant_1001" {
		t.Fatalf("upsert dsn = %q", tenantSvc.lastUpsertDSN)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/admin/v1/tenants/1001/database", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status = %d, want %d", rec.Code, http.StatusOK)
	}
	if tenantSvc.lastDeleteTenantID != 1001 {
		t.Fatalf("delete tenant id = %d, want 1001", tenantSvc.lastDeleteTenantID)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/admin/v1/tenants/databases:reload", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reload status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !tenantSvc.reloadCalled {
		t.Fatal("reload was not called")
	}
}
