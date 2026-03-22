package router

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	adminapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/admin"
	authapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/auth"
	categoryapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/category"
	disputeapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/dispute"
	listingapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/listing"
	orderapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/order"
	userapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/user"
	authdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/auth"
	categorydomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/category"
	disputedomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/dispute"
	listingdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/listing"
	orderdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/order"
	userdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/user"
	platformauth "github.com/jiazaiwanbi/second-hand-platform/internal/platform/auth"
	"github.com/jiazaiwanbi/second-hand-platform/internal/platform/logger"
	"github.com/jiazaiwanbi/second-hand-platform/internal/transport/http/handler"
)

type memoryUserRepo struct {
	users  map[int64]userdomain.User
	byMail map[string]int64
	nextID int64
}

type memoryListingRepo struct {
	listings map[int64]listingdomain.Listing
	nextID   int64
}

type memoryOrderRepo struct {
	orders   map[int64]orderdomain.Order
	nextID   int64
	listings *memoryListingRepo
}

type memoryCategoryRepo struct {
	items []categorydomain.Category
}

type memoryDisputeRepo struct {
	disputes map[int64]disputedomain.Dispute
	messages map[int64][]disputedomain.Message
	nextID   int64
	nextMsg  int64
	orders   *memoryOrderRepo
}

type testApp struct {
	router       http.Handler
	userRepo     *memoryUserRepo
	tokenManager *platformauth.TokenManager
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{users: map[int64]userdomain.User{}, byMail: map[string]int64{}, nextID: 1}
}

func newMemoryListingRepo() *memoryListingRepo {
	return &memoryListingRepo{listings: map[int64]listingdomain.Listing{}, nextID: 1}
}

func newMemoryOrderRepo(listings *memoryListingRepo) *memoryOrderRepo {
	return &memoryOrderRepo{orders: map[int64]orderdomain.Order{}, nextID: 1, listings: listings}
}

func newMemoryCategoryRepo() *memoryCategoryRepo {
	return &memoryCategoryRepo{items: []categorydomain.Category{{ID: 1, Name: "electronics"}, {ID: 2, Name: "books"}}}
}

func newMemoryDisputeRepo(orders *memoryOrderRepo) *memoryDisputeRepo {
	return &memoryDisputeRepo{disputes: map[int64]disputedomain.Dispute{}, messages: map[int64][]disputedomain.Message{}, nextID: 1, nextMsg: 1, orders: orders}
}

func (r *memoryUserRepo) Create(_ context.Context, user userdomain.User) (userdomain.User, error) {
	if _, exists := r.byMail[user.Email]; exists {
		return userdomain.User{}, authdomain.ErrEmailAlreadyExists
	}
	user.ID = r.nextID
	user.CreatedAt = time.Now()
	user.UpdatedAt = user.CreatedAt
	if user.Status == "" {
		user.Status = userdomain.StatusActive
	}
	r.nextID++
	r.users[user.ID] = user
	r.byMail[user.Email] = user.ID
	return user, nil
}

func (r *memoryUserRepo) FindByEmail(_ context.Context, email string) (userdomain.User, error) {
	id, ok := r.byMail[email]
	if !ok {
		return userdomain.User{}, userdomain.ErrUserNotFound
	}
	return r.users[id], nil
}

func (r *memoryUserRepo) FindByID(_ context.Context, id int64) (userdomain.User, error) {
	user, ok := r.users[id]
	if !ok {
		return userdomain.User{}, userdomain.ErrUserNotFound
	}
	return user, nil
}

func (r *memoryUserRepo) UpdateProfile(_ context.Context, id int64, nickname string, bio string) (userdomain.User, error) {
	user, ok := r.users[id]
	if !ok {
		return userdomain.User{}, userdomain.ErrUserNotFound
	}
	user.Nickname = nickname
	user.Bio = bio
	user.UpdatedAt = time.Now()
	r.users[id] = user
	return user, nil
}

func (r *memoryUserRepo) UpdateStatus(_ context.Context, id int64, status userdomain.Status) (userdomain.User, error) {
	user, ok := r.users[id]
	if !ok {
		return userdomain.User{}, userdomain.ErrUserNotFound
	}
	user.Status = status
	user.UpdatedAt = time.Now()
	r.users[id] = user
	return user, nil
}

func (r *memoryUserRepo) List(_ context.Context, page int, pageSize int) ([]userdomain.User, int, error) {
	items := make([]userdomain.User, 0, len(r.users))
	for _, item := range r.users {
		items = append(items, item)
	}
	return paginateUsers(items, page, pageSize), len(items), nil
}

func (r *memoryUserRepo) seedAdmin() userdomain.User {
	admin, _ := userdomain.New("admin@example.com", "$2a$10$seeded", "admin")
	admin.Role = userdomain.RoleAdmin
	admin.Status = userdomain.StatusActive
	created, _ := r.Create(context.Background(), admin)
	return created
}

func paginateUsers(items []userdomain.User, page int, pageSize int) []userdomain.User {
	start := (page - 1) * pageSize
	if start >= len(items) {
		return []userdomain.User{}
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

func (r *memoryListingRepo) Create(_ context.Context, listing listingdomain.Listing) (listingdomain.Listing, error) {
	listing.ID = r.nextID
	listing.CreatedAt = time.Now()
	listing.UpdatedAt = listing.CreatedAt
	r.nextID++
	r.listings[listing.ID] = listing
	return listing, nil
}

func (r *memoryListingRepo) GetByID(_ context.Context, id int64) (listingdomain.Listing, error) {
	item, ok := r.listings[id]
	if !ok {
		return listingdomain.Listing{}, listingdomain.ErrListingNotFound
	}
	return item, nil
}

func (r *memoryListingRepo) Update(_ context.Context, listing listingdomain.Listing) (listingdomain.Listing, error) {
	if _, ok := r.listings[listing.ID]; !ok {
		return listingdomain.Listing{}, listingdomain.ErrListingNotFound
	}
	listing.UpdatedAt = time.Now()
	r.listings[listing.ID] = listing
	return listing, nil
}

func (r *memoryListingRepo) List(_ context.Context, _ listingapp.ListFilter) ([]listingdomain.Listing, int, error) {
	items := make([]listingdomain.Listing, 0)
	for _, item := range r.listings {
		if item.Status == listingdomain.StatusPublished {
			items = append(items, item)
		}
	}
	return items, len(items), nil
}

func (r *memoryListingRepo) ListAll(_ context.Context, _ int, _ int) ([]listingdomain.Listing, int, error) {
	items := make([]listingdomain.Listing, 0, len(r.listings))
	for _, item := range r.listings {
		items = append(items, item)
	}
	return items, len(items), nil
}

func (r *memoryListingRepo) ListBySeller(_ context.Context, sellerID int64, _ int, _ int) ([]listingdomain.Listing, int, error) {
	items := make([]listingdomain.Listing, 0)
	for _, item := range r.listings {
		if item.SellerID == sellerID {
			items = append(items, item)
		}
	}
	return items, len(items), nil
}

func (r *memoryOrderRepo) Create(_ context.Context, input orderapp.CreateInput) (orderdomain.Order, error) {
	listing, ok := r.listings.listings[input.ListingID]
	if !ok {
		return orderdomain.Order{}, orderdomain.ErrListingUnavailable
	}
	order, err := orderdomain.New(listing.ID, input.BuyerID, listing.SellerID)
	if err != nil {
		return orderdomain.Order{}, err
	}
	reserved, err := listing.Reserve()
	if err != nil {
		return orderdomain.Order{}, orderdomain.ErrListingUnavailable
	}
	r.listings.listings[listing.ID] = reserved
	order.ID = r.nextID
	order.CreatedAt = time.Now()
	order.UpdatedAt = order.CreatedAt
	r.nextID++
	r.orders[order.ID] = order
	return order, nil
}

func (r *memoryOrderRepo) GetByID(_ context.Context, id int64) (orderdomain.Order, error) {
	order, ok := r.orders[id]
	if !ok {
		return orderdomain.Order{}, orderdomain.ErrOrderNotFound
	}
	return order, nil
}

func (r *memoryOrderRepo) UpdateStatus(_ context.Context, order orderdomain.Order) (orderdomain.Order, error) {
	current, ok := r.orders[order.ID]
	if !ok {
		return orderdomain.Order{}, orderdomain.ErrOrderNotFound
	}
	listing := r.listings.listings[current.ListingID]
	switch order.Status {
	case orderdomain.StatusCancelled:
		listing, _ = listing.ReleaseReservation()
		r.listings.listings[listing.ID] = listing
	case orderdomain.StatusCompleted:
		if listing.Status != listingdomain.StatusSold {
			listing, _ = listing.MarkSold()
			r.listings.listings[listing.ID] = listing
		}
	}
	order.CreatedAt = current.CreatedAt
	order.UpdatedAt = time.Now()
	r.orders[order.ID] = order
	return order, nil
}

func (r *memoryOrderRepo) ListMine(_ context.Context, userID int64, _ int, _ int) ([]orderdomain.Order, int, error) {
	items := make([]orderdomain.Order, 0)
	for _, item := range r.orders {
		if item.BuyerID == userID || item.SellerID == userID {
			items = append(items, item)
		}
	}
	return items, len(items), nil
}

func (r *memoryCategoryRepo) List(_ context.Context) ([]categorydomain.Category, error) {
	return r.items, nil
}

func (r *memoryDisputeRepo) Open(_ context.Context, input disputeapp.OpenInput) (disputedomain.Dispute, error) {
	order, err := r.orders.GetByID(context.Background(), input.OrderID)
	if err != nil {
		return disputedomain.Dispute{}, err
	}
	updatedOrder, err := order.OpenDispute(input.BuyerID)
	if err != nil {
		return disputedomain.Dispute{}, err
	}
	r.orders.orders[order.ID] = updatedOrder
	item, message, err := disputedomain.New(order.ID, order.BuyerID, order.SellerID, input.Content)
	if err != nil {
		return disputedomain.Dispute{}, err
	}
	item.ID = r.nextID
	item.CreatedAt = time.Now()
	item.UpdatedAt = item.CreatedAt
	r.nextID++
	r.disputes[item.ID] = item
	message.ID = r.nextMsg
	message.DisputeID = item.ID
	message.CreatedAt = time.Now()
	r.nextMsg++
	r.messages[item.ID] = []disputedomain.Message{message}
	return item, nil
}

func (r *memoryDisputeRepo) GetByID(_ context.Context, id int64) (disputedomain.Dispute, []disputedomain.Message, error) {
	item, ok := r.disputes[id]
	if !ok {
		return disputedomain.Dispute{}, nil, disputedomain.ErrDisputeNotFound
	}
	messages := append([]disputedomain.Message(nil), r.messages[id]...)
	return item, messages, nil
}

func (r *memoryDisputeRepo) AddMessage(_ context.Context, message disputedomain.Message) (disputedomain.Message, error) {
	message.ID = r.nextMsg
	message.CreatedAt = time.Now()
	r.nextMsg++
	r.messages[message.DisputeID] = append(r.messages[message.DisputeID], message)
	return message, nil
}

func (r *memoryDisputeRepo) ListMine(_ context.Context, userID int64, _ int, _ int) ([]disputedomain.Dispute, int, error) {
	items := make([]disputedomain.Dispute, 0)
	for _, item := range r.disputes {
		if item.BuyerID == userID || item.SellerID == userID {
			items = append(items, item)
		}
	}
	return items, len(items), nil
}

func (r *memoryDisputeRepo) ListAll(_ context.Context, _ int, _ int) ([]disputedomain.Dispute, int, error) {
	items := make([]disputedomain.Dispute, 0, len(r.disputes))
	for _, item := range r.disputes {
		items = append(items, item)
	}
	return items, len(items), nil
}

func (r *memoryDisputeRepo) Resolve(_ context.Context, dispute disputedomain.Dispute) (disputedomain.Dispute, error) {
	current, ok := r.disputes[dispute.ID]
	if !ok {
		return disputedomain.Dispute{}, disputedomain.ErrDisputeNotFound
	}
	order, _ := r.orders.GetByID(context.Background(), current.OrderID)
	var updatedOrder orderdomain.Order
	var err error
	if *dispute.Winner == disputedomain.WinnerBuyer {
		updatedOrder, err = order.ResolveForBuyerWin()
	} else {
		updatedOrder, err = order.ResolveForSellerWin()
	}
	if err != nil {
		return disputedomain.Dispute{}, err
	}
	r.orders.orders[order.ID] = updatedOrder
	dispute.CreatedAt = current.CreatedAt
	dispute.UpdatedAt = time.Now()
	r.disputes[dispute.ID] = dispute
	return dispute, nil
}

type stubReadyHandler struct{}

func (stubReadyHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ready"}`))
}

func buildTestApp(t *testing.T) testApp {
	t.Helper()
	userRepo := newMemoryUserRepo()
	listingRepo := newMemoryListingRepo()
	orderRepo := newMemoryOrderRepo(listingRepo)
	categoryRepo := newMemoryCategoryRepo()
	disputeRepo := newMemoryDisputeRepo(orderRepo)
	tokenManager := platformauth.NewTokenManager("test-secret", time.Hour)
	authService := authapp.NewService(userRepo, tokenManager)
	userService := userapp.NewService(userRepo)
	categoryService := categoryapp.NewService(categoryRepo)
	listingService := listingapp.NewService(listingRepo)
	orderService := orderapp.NewService(orderRepo)
	disputeService := disputeapp.NewService(disputeRepo)
	adminService := adminapp.NewService(userRepo, listingRepo)
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	listingHandler := handler.NewListingHandler(listingService, categoryService)
	orderHandler := handler.NewOrderHandler(orderService)
	disputeHandler := handler.NewDisputeHandler(disputeService)
	adminHandler := handler.NewAdminHandler(adminService, disputeService)
	appLogger := logger.New()
	return testApp{
		router:       New(appLogger, time.Second, tokenManager, stubReadyHandler{}, authHandler, userHandler, listingHandler, orderHandler, adminHandler, disputeHandler),
		userRepo:     userRepo,
		tokenManager: tokenManager,
	}
}

func registerAndToken(t *testing.T, router http.Handler, email string) string {
	t.Helper()
	registerBody := []byte(`{"email":"` + email + `","password":"secret12","nickname":"tester"}`)
	registerReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(registerBody))
	registerReq.Header.Set("Content-Type", "application/json")
	registerRec := httptest.NewRecorder()
	router.ServeHTTP(registerRec, registerReq)
	if registerRec.Code != http.StatusOK {
		t.Fatalf("register expected 200, got %d body=%s", registerRec.Code, registerRec.Body.String())
	}

	var registerResp struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(registerRec.Body.Bytes(), &registerResp); err != nil {
		t.Fatalf("unmarshal register: %v", err)
	}
	return registerResp.Data.AccessToken
}

func adminToken(t *testing.T, app testApp) string {
	t.Helper()
	admin := app.userRepo.seedAdmin()
	token, err := app.tokenManager.Generate(admin.ID, admin.Role)
	if err != nil {
		t.Fatalf("generate admin token: %v", err)
	}
	return token
}

func TestRegisterLoginAndMeFlow(t *testing.T) {
	t.Parallel()
	app := buildTestApp(t)
	token := registerAndToken(t, app.router, "test@example.com")

	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+token)
	meRec := httptest.NewRecorder()
	app.router.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("me expected 200, got %d body=%s", meRec.Code, meRec.Body.String())
	}
}

func TestUnauthorizedMe(t *testing.T) {
	t.Parallel()
	app := buildTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	rec := httptest.NewRecorder()
	app.router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	t.Parallel()
	app := buildTestApp(t)
	_ = registerAndToken(t, app.router, "test@example.com")

	loginBody := []byte(`{"email":"test@example.com","password":"wrongpass"}`)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	app.router.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", loginRec.Code)
	}
}

func TestAdminCanDisableUserAndDisabledUserCannotLogin(t *testing.T) {
	t.Parallel()
	app := buildTestApp(t)
	_ = registerAndToken(t, app.router, "disabled@example.com")
	adminBearer := adminToken(t, app)

	updateReq := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/users/1", bytes.NewReader([]byte(`{"status":"disabled"}`)))
	updateReq.Header.Set("Authorization", "Bearer "+adminBearer)
	updateReq.Header.Set("Content-Type", "application/json")
	updateRec := httptest.NewRecorder()
	app.router.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("disable user expected 200, got %d body=%s", updateRec.Code, updateRec.Body.String())
	}

	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader([]byte(`{"email":"disabled@example.com","password":"secret12"}`)))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	app.router.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusForbidden {
		t.Fatalf("disabled user login expected 403, got %d body=%s", loginRec.Code, loginRec.Body.String())
	}
}

func TestAdminApprovesListingBeforeOrder(t *testing.T) {
	t.Parallel()
	app := buildTestApp(t)
	sellerToken := registerAndToken(t, app.router, "seller@example.com")
	buyerToken := registerAndToken(t, app.router, "buyer@example.com")
	adminBearer := adminToken(t, app)

	createListingBody := []byte(`{"category_id":1,"title":"iPad Pro","description":"tablet in good condition","price_cents":320000,"publish":true}`)
	createListingReq := httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewReader(createListingBody))
	createListingReq.Header.Set("Authorization", "Bearer "+sellerToken)
	createListingReq.Header.Set("Content-Type", "application/json")
	createListingRec := httptest.NewRecorder()
	app.router.ServeHTTP(createListingRec, createListingReq)
	if createListingRec.Code != http.StatusOK {
		t.Fatalf("create listing expected 200, got %d body=%s", createListingRec.Code, createListingRec.Body.String())
	}

	createOrderReq := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader([]byte(`{"listing_id":1}`)))
	createOrderReq.Header.Set("Authorization", "Bearer "+buyerToken)
	createOrderReq.Header.Set("Content-Type", "application/json")
	createOrderRec := httptest.NewRecorder()
	app.router.ServeHTTP(createOrderRec, createOrderReq)
	if createOrderRec.Code != http.StatusBadRequest {
		t.Fatalf("order before approval expected 400, got %d body=%s", createOrderRec.Code, createOrderRec.Body.String())
	}

	approveReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/listings/1/approve", nil)
	approveReq.Header.Set("Authorization", "Bearer "+adminBearer)
	approveRec := httptest.NewRecorder()
	app.router.ServeHTTP(approveRec, approveReq)
	if approveRec.Code != http.StatusOK {
		t.Fatalf("approve listing expected 200, got %d body=%s", approveRec.Code, approveRec.Body.String())
	}

	createOrderReq = httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader([]byte(`{"listing_id":1}`)))
	createOrderReq.Header.Set("Authorization", "Bearer "+buyerToken)
	createOrderReq.Header.Set("Content-Type", "application/json")
	createOrderRec = httptest.NewRecorder()
	app.router.ServeHTTP(createOrderRec, createOrderReq)
	if createOrderRec.Code != http.StatusOK {
		t.Fatalf("order after approval expected 200, got %d body=%s", createOrderRec.Code, createOrderRec.Body.String())
	}
}

func TestDisputeWorkflow(t *testing.T) {
	t.Parallel()
	app := buildTestApp(t)
	sellerToken := registerAndToken(t, app.router, "seller2@example.com")
	buyerToken := registerAndToken(t, app.router, "buyer2@example.com")
	adminBearer := adminToken(t, app)

	createListingReq := httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewReader([]byte(`{"category_id":1,"title":"Bike","description":"good bike","price_cents":50000,"publish":true}`)))
	createListingReq.Header.Set("Authorization", "Bearer "+sellerToken)
	createListingReq.Header.Set("Content-Type", "application/json")
	createListingRec := httptest.NewRecorder()
	app.router.ServeHTTP(createListingRec, createListingReq)
	if createListingRec.Code != http.StatusOK {
		t.Fatalf("create listing expected 200, got %d body=%s", createListingRec.Code, createListingRec.Body.String())
	}

	approveReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/listings/1/approve", nil)
	approveReq.Header.Set("Authorization", "Bearer "+adminBearer)
	approveRec := httptest.NewRecorder()
	app.router.ServeHTTP(approveRec, approveReq)
	if approveRec.Code != http.StatusOK {
		t.Fatalf("approve listing expected 200, got %d body=%s", approveRec.Code, approveRec.Body.String())
	}

	createOrderReq := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader([]byte(`{"listing_id":1}`)))
	createOrderReq.Header.Set("Authorization", "Bearer "+buyerToken)
	createOrderReq.Header.Set("Content-Type", "application/json")
	createOrderRec := httptest.NewRecorder()
	app.router.ServeHTTP(createOrderRec, createOrderReq)
	if createOrderRec.Code != http.StatusOK {
		t.Fatalf("create order expected 200, got %d body=%s", createOrderRec.Code, createOrderRec.Body.String())
	}

	for _, action := range []struct{ path, token string }{
		{"/api/v1/orders/1/pay", buyerToken},
		{"/api/v1/orders/1/ship", sellerToken},
		{"/api/v1/orders/1/receive", buyerToken},
	} {
		req := httptest.NewRequest(http.MethodPost, action.path, nil)
		req.Header.Set("Authorization", "Bearer "+action.token)
		rec := httptest.NewRecorder()
		app.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s expected 200, got %d body=%s", action.path, rec.Code, rec.Body.String())
		}
	}

	openDisputeReq := httptest.NewRequest(http.MethodPost, "/api/v1/orders/1/disputes", bytes.NewReader([]byte(`{"content":"item damaged"}`)))
	openDisputeReq.Header.Set("Authorization", "Bearer "+buyerToken)
	openDisputeReq.Header.Set("Content-Type", "application/json")
	openDisputeRec := httptest.NewRecorder()
	app.router.ServeHTTP(openDisputeRec, openDisputeReq)
	if openDisputeRec.Code != http.StatusOK {
		t.Fatalf("open dispute expected 200, got %d body=%s", openDisputeRec.Code, openDisputeRec.Body.String())
	}

	messageReq := httptest.NewRequest(http.MethodPost, "/api/v1/disputes/1/messages", bytes.NewReader([]byte(`{"content":"seller reply"}`)))
	messageReq.Header.Set("Authorization", "Bearer "+sellerToken)
	messageReq.Header.Set("Content-Type", "application/json")
	messageRec := httptest.NewRecorder()
	app.router.ServeHTTP(messageRec, messageReq)
	if messageRec.Code != http.StatusOK {
		t.Fatalf("add dispute message expected 200, got %d body=%s", messageRec.Code, messageRec.Body.String())
	}

	resolveReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/disputes/1/resolve", bytes.NewReader([]byte(`{"winner":"buyer","resolution":"direct_refund"}`)))
	resolveReq.Header.Set("Authorization", "Bearer "+adminBearer)
	resolveReq.Header.Set("Content-Type", "application/json")
	resolveRec := httptest.NewRecorder()
	app.router.ServeHTTP(resolveRec, resolveReq)
	if resolveRec.Code != http.StatusOK {
		t.Fatalf("resolve dispute expected 200, got %d body=%s", resolveRec.Code, resolveRec.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/disputes/1", nil)
	getReq.Header.Set("Authorization", "Bearer "+buyerToken)
	getRec := httptest.NewRecorder()
	app.router.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get dispute expected 200, got %d body=%s", getRec.Code, getRec.Body.String())
	}
}
