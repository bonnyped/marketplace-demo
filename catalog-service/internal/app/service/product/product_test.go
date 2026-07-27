package sproduct

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/bonnyped/catalog-service/internal/app/entity"
	"github.com/bonnyped/catalog-service/internal/app/repository/mocks"
	"github.com/bonnyped/catalog-service/internal/pkg/testutil"
)

var (
	listErr            = errors.New("list failed")
	getByGUIDsErr      = errors.New("get by GUIDs failed")
	srvTargetMethodErr = errors.New("target method failed")
)

type createProductSuite struct {
	suite.Suite
	srv          *srv
	productRepo  *mocks.MockProduct
	categoryRepo *mocks.MockCategory
	ctx          context.Context
}

func (s *createProductSuite) SetupTest() {
	s.ctx = context.Background()
	s.productRepo = mocks.NewMockProduct(s.T())
	s.categoryRepo = mocks.NewMockCategory(s.T())
	s.srv = &srv{
		repoProduct:  s.productRepo,
		repoCategory: s.categoryRepo,
	}
}

func TestCreateProductSuite(t *testing.T) {
	suite.Run(t, new(createProductSuite))
}

func (s *createProductSuite) TestCreate() {
	type args struct {
		req entity.RequestProductCreate
	}
	type want struct {
		err error
	}

	categoryGUID := uuid.Must(uuid.NewV4())

	testCases := []struct {
		name    string
		args    args
		want    want
		prepare func(args args)
	}{
		{
			name: "success",
			args: args{
				req: entity.RequestProductCreate{
					Name:         "Test Product",
					Description:  testutil.PtrString("A test product"),
					Price:        1000,
					CategoryGUID: categoryGUID,
				},
			},
			want: want{err: nil},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{}, nil).
					Once()

				s.categoryRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.req.CategoryGUID}).
					Return([]entity.Category{{GUID: categoryGUID}}, nil).
					Once()

				s.productRepo.EXPECT().
					Create(s.ctx, mock.MatchedBy(func(p entity.Product) bool {
						return p.Name == args.req.Name &&
							p.Description == args.req.Description &&
							p.Price == args.req.Price &&
							p.CategoryGUID == args.req.CategoryGUID
					})).
					Return(nil).
					Once()
			},
		},
		{
			name: "already exists",
			args: args{
				req: entity.RequestProductCreate{
					Name:         "Existing Product",
					Price:        500,
					CategoryGUID: categoryGUID,
				},
			},
			want: want{err: entity.ErrAlreadyExists},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{{Name: "Existing Product"}}, nil).
					Once()
			},
		},
		{
			name: "category not found",
			args: args{
				req: entity.RequestProductCreate{
					Name:         "New Product",
					Price:        1000,
					CategoryGUID: categoryGUID,
				},
			},
			want: want{err: entity.ErrNotFound},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{}, nil).
					Once()

				s.categoryRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.req.CategoryGUID}).
					Return([]entity.Category{}, nil).
					Once()
			},
		},
		{
			name: "list error",
			args: args{
				req: entity.RequestProductCreate{Name: "abracadabra"},
			},
			want: want{err: listErr},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{}, listErr).
					Once()
			},
		},
		{
			name: "get by GUIDs fail",
			args: args{
				req: entity.RequestProductCreate{
					Name:         "abracadabra",
					CategoryGUID: categoryGUID,
				},
			},
			want: want{err: getByGUIDsErr},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{}, nil).
					Once()

				s.categoryRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.req.CategoryGUID}).
					Return([]entity.Category{}, getByGUIDsErr).
					Once()
			},
		},
		{
			name: "create fail",
			args: args{
				req: entity.RequestProductCreate{
					Name:         "Test Product",
					Description:  testutil.PtrString("A test product"),
					Price:        1000,
					CategoryGUID: categoryGUID,
				},
			},
			want: want{err: srvTargetMethodErr},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{}, nil).
					Once()

				s.categoryRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.req.CategoryGUID}).
					Return([]entity.Category{{GUID: args.req.CategoryGUID}}, nil).
					Once()

				s.productRepo.EXPECT().
					Create(s.ctx, mock.MatchedBy(func(p entity.Product) bool {
						return p.Name == args.req.Name &&
							p.Description == args.req.Description &&
							p.Price == args.req.Price &&
							p.CategoryGUID == args.req.CategoryGUID
					})).
					Return(srvTargetMethodErr).
					Once()
			},
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			tc.prepare(tc.args)

			result, err := s.srv.Create(s.ctx, tc.args.req)

			if tc.want.err != nil {
				s.ErrorIs(err, tc.want.err)
				s.Empty(result.GUID)
			} else {
				s.NoError(err)
				s.NotEmpty(result.GUID)
				s.Equal(tc.args.req.Name, result.Name)
				s.Equal(tc.args.req.Description, result.Description)
				s.Equal(tc.args.req.Price, result.Price)
				s.Equal(tc.args.req.CategoryGUID, result.CategoryGUID)
			}
		})
	}
}

type getByGUIDsProductSuite struct {
	suite.Suite
	srv          *srv
	productRepo  *mocks.MockProduct
	categoryRepo *mocks.MockCategory
	ctx          context.Context
}

func (s *getByGUIDsProductSuite) SetupTest() {
	s.ctx = context.Background()
	s.productRepo = mocks.NewMockProduct(s.T())
	s.categoryRepo = mocks.NewMockCategory(s.T())
	s.srv = &srv{
		repoProduct:  s.productRepo,
		repoCategory: s.categoryRepo,
	}
}

func TestGetByGUIDsProductSuite(t *testing.T) {
	suite.Run(t, new(getByGUIDsProductSuite))
}

func (s *getByGUIDsProductSuite) TestGetByGUIDs() {
	type args struct {
		guids []uuid.UUID
	}
	type want struct {
		products []entity.Product
		err      error
	}

	fullArgs := args{guids: []uuid.UUID{uuid.Must(uuid.NewV4())}}

	createdAt := time.Date(2026, time.July, 28, 12, 0, 0, 0, time.UTC)
	categoryGUID := uuid.Must(uuid.FromString("f47ac10b-58cc-4372-a567-0e02b2c3d479"))
	product := entity.Product{
		ID:           1,
		GUID:         fullArgs.guids[0],
		Name:         "Laptop",
		Description:  testutil.PtrString("Work laptop"),
		Price:        100_000,
		CategoryGUID: categoryGUID,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
		Category: &entity.Category{
			ID:        1,
			GUID:      categoryGUID,
			Name:      "Electronics",
			CreatedAt: createdAt,
			UpdatedAt: createdAt,
		},
	}

	testCases := []struct {
		name    string
		args    args
		want    want
		prepare func(args args)
	}{
		{name: "single product found",
			args: fullArgs,
			want: want{
				products: []entity.Product{product},
				err:      nil,
			},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					GetByGUIDs(context.Background(), args.guids).
					Return([]entity.Product{product}, nil).
					Once()
			},
		},
		{
			name: "not found returns empty slice",
			args: fullArgs,
			want: want{products: []entity.Product{},
				err: nil,
			},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					GetByGUIDs(context.Background(), args.guids).
					Return([]entity.Product{}, nil).
					Once()
			},
		},
	}
	for _, tc := range testCases {
		s.Run(tc.name, func() {
			tc.prepare(tc.args)

			products, err := s.srv.GetByGUIDs(context.Background(), tc.args.guids)

			result := want{products: products,
				err: err}

			s.NoError(result.err)
			s.Len(tc.want.products, len(result.products))
			s.Equal(tc.want, result)
		})

	}
}

type deleteProductSuite struct {
	suite.Suite
	srv          *srv
	categoryRepo *mocks.MockCategory
	productRepo  *mocks.MockProduct
	ctx          context.Context
}

func (s *deleteProductSuite) SetupTest() {
	s.ctx = context.Background()
	s.categoryRepo = mocks.NewMockCategory(s.T())
	s.productRepo = mocks.NewMockProduct(s.T())
	s.srv = &srv{
		repoCategory: s.categoryRepo,
		repoProduct:  s.productRepo,
	}
}

func TestDeleteProductSuite(t *testing.T) {
	suite.Run(t, new(deleteProductSuite))
}

func (s *deleteProductSuite) TestDelete() {
	deleteErr := errors.New("delete failed")

	type args struct {
		guid uuid.UUID
	}

	type want struct {
		err error
	}

	fullArgs := args{
		guid: uuid.Must(uuid.NewV4()),
	}

	testCases := []struct {
		name    string
		args    args
		want    want
		prepare func(args args)
	}{
		{
			name: "success",
			args: fullArgs,
			want: want{err: nil},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.guid}).
					Return([]entity.Product{entity.Product{GUID: args.guid}}, nil).
					Once()

				s.productRepo.EXPECT().
					Delete(s.ctx, args.guid).
					Return(nil).
					Once()
			},
		},
		{
			name: "not found",
			args: fullArgs,
			want: want{err: entity.ErrNotFound},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.guid}).
					Return([]entity.Product{}, nil).
					Once()
			},
		},
		{
			name: "delete error",
			args: fullArgs,
			want: want{err: deleteErr},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.guid}).
					Return([]entity.Product{entity.Product{GUID: args.guid}}, nil).
					Once()

				s.productRepo.EXPECT().
					Delete(s.ctx, args.guid).
					Return(deleteErr).
					Once()
			},
		},
		{
			name: "get by GUIDs error",
			args: fullArgs,
			want: want{err: getByGUIDsErr},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.guid}).
					Return(nil, getByGUIDsErr).
					Once()
			},
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {

			tc.prepare(tc.args)

			err := s.srv.Delete(s.ctx, tc.args.guid)

			if tc.want.err == nil {
				s.NoError(err)
			} else {
				s.ErrorIs(err, tc.want.err)
			}
		})
	}

}

type listProductSuite struct {
	suite.Suite
	productRepo  *mocks.MockProduct
	categoryRepo *mocks.MockCategory
	srv          *srv
	ctx          context.Context
}

func (s *listProductSuite) SetupTest() {
	s.categoryRepo = mocks.NewMockCategory(s.T())
	s.productRepo = mocks.NewMockProduct(s.T())
	s.srv = &srv{
		repoCategory: s.categoryRepo,
		repoProduct:  s.productRepo,
	}
	s.ctx = context.Background()
}

func TestListProductSuite(t *testing.T) {
	suite.Run(t, new(listProductSuite))
}

func (s *listProductSuite) TestList() {
	type args struct {
		req entity.RequestProductList
	}

	type want struct {
		products []entity.Product
		len      int
		err      error
	}

	categoryGUID := uuid.Must(uuid.NewV4())

	fullArgs := args{req: entity.RequestProductList{
		CategoryGUID: &categoryGUID,
	}}

	product := entity.Product{
		Name:         "TV",
		Price:        1000,
		CategoryGUID: categoryGUID,
	}

	testCases := []struct {
		name    string
		args    args
		want    want
		prepare func(args args)
	}{
		{
			name: "success",
			args: fullArgs,
			want: want{
				products: []entity.Product{product},
				err:      nil,
				len:      1,
			},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					List(s.ctx, (*string)(nil), args.req.CategoryGUID).
					Return([]entity.Product{product}, nil).
					Once()
			},
		},
		{
			name: "empty result",
			args: args{req: entity.RequestProductList{CategoryGUID: (*uuid.UUID)(nil)}},
			want: want{
				products: []entity.Product{},
				err:      nil,
				len:      0,
			},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					List(s.ctx, (*string)(nil), args.req.CategoryGUID).
					Return([]entity.Product{}, nil).
					Once()
			},
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			tc.prepare(tc.args)

			products, err := s.srv.List(s.ctx, tc.args.req)

			s.NoError(err)
			s.Len(products, tc.want.len)
			if len(products) > 0 {
				s.Equal(product.Name, products[0].Name)
				s.Equal(product.Price, products[0].Price)
			}
		})
	}
}

type updateProductSuite struct {
	suite.Suite
	categoryRepo *mocks.MockCategory
	productRepo  *mocks.MockProduct
	srv          *srv
	ctx          context.Context
}

func (s *updateProductSuite) SetupTest() {
	s.categoryRepo = mocks.NewMockCategory(s.T())
	s.productRepo = mocks.NewMockProduct(s.T())
	s.srv = &srv{
		repoCategory: s.categoryRepo,
		repoProduct:  s.productRepo,
	}
	s.ctx = context.Background()
}

func TestUpdateProductSuite(t *testing.T) {
	suite.Run(t, new(updateProductSuite))
}

func (s *updateProductSuite) TestUpdate() {
	type args struct {
		productGUID uuid.UUID
		req         entity.RequestProductUpdate
	}

	type want struct {
		err     error
		product entity.Product
	}

	product := newProductFixture()
	product.GUID = uuid.Must(uuid.NewV4())
	newCategoryGUID := uuid.Must(uuid.NewV4())

	testCases := []struct {
		name    string
		args    args
		want    want
		prepare func(args args)
	}{
		{name: "full update",
			args: args{
				productGUID: product.GUID,
				req: entity.RequestProductUpdate{
					Name:         "new name",
					Description:  testutil.PtrString("new description"),
					Price:        testutil.PtrInt64(64),
					CategoryGUID: newCategoryGUID,
				},
			},
			want: want{product: entity.Product{
				GUID:         product.GUID,
				Name:         "new name",
				Description:  testutil.PtrString("new description"),
				Price:        64,
				CategoryGUID: newCategoryGUID,
			}},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return([]entity.Product{{GUID: args.productGUID}}, nil).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{}, nil).
					Once()

				s.categoryRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.req.CategoryGUID}).
					Return([]entity.Category{{GUID: args.req.CategoryGUID}}, nil).
					Once()

				s.productRepo.EXPECT().
					Update(s.ctx, mock.MatchedBy(func(p entity.Product) bool {
						return p.Name == args.req.Name &&
							*p.Description == *args.req.Description &&
							p.Price == *args.req.Price &&
							p.CategoryGUID == args.req.CategoryGUID &&
							p.GUID == args.productGUID &&
							p.UpdatedAt.After(time.Time{})
					})).
					Return(nil).
					Once()

			},
		},
		{name: "partial update - name only",
			args: args{
				productGUID: product.GUID,
				req: entity.RequestProductUpdate{
					Name: "new name",
				},
			},
			want: want{product: entity.Product{
				GUID:         product.GUID,
				Name:         "new name",
				Description:  product.Description,
				Price:        product.Price,
				CategoryGUID: product.CategoryGUID,
			}},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return([]entity.Product{product}, nil).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{}, nil).
					Once()

				s.productRepo.EXPECT().
					Update(s.ctx, mock.MatchedBy(func(p entity.Product) bool {
						return p.Name == args.req.Name &&
							p.GUID == args.productGUID &&
							p.Description == product.Description &&
							p.Price == product.Price &&
							p.CategoryGUID == product.CategoryGUID &&
							p.UpdatedAt.After(product.UpdatedAt)
					})).
					Return(nil).
					Once()
			},
		},
		{name: "not found",
			args: args{
				productGUID: uuid.Must(uuid.NewV4()),
				req:         entity.RequestProductUpdate{},
			},
			want: want{err: entity.ErrNotFound},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return([]entity.Product{}, nil).
					Once()
			},
		},
		{name: "get product by GUIDs error",
			args: args{productGUID: uuid.Must(uuid.NewV4())},
			want: want{err: getByGUIDsErr},
			prepare: func(args args) {
				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return(nil, getByGUIDsErr).
					Once()
			},
		},
		{name: "list error",
			args: args{
				productGUID: uuid.Must(uuid.NewV4()),
				req:         entity.RequestProductUpdate{Name: "new name"},
			},
			want: want{err: listErr},
			prepare: func(args args) {
				existingProduct := entity.Product{GUID: args.productGUID}

				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return([]entity.Product{existingProduct}, nil).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return(nil, listErr).
					Once()
			},
		},
		{name: "get category by GUIDs error",
			args: args{
				productGUID: uuid.Must(uuid.NewV4()),
				req: entity.RequestProductUpdate{
					CategoryGUID: uuid.Must(uuid.NewV4()),
				},
			},
			want: want{err: getByGUIDsErr},
			prepare: func(args args) {
				existingProduct := entity.Product{GUID: args.productGUID}

				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return([]entity.Product{existingProduct}, nil).
					Once()

				s.categoryRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.req.CategoryGUID}).
					Return(nil, getByGUIDsErr).
					Once()
			},
		},
		{name: "update error",
			args: args{
				productGUID: uuid.Must(uuid.NewV4()),
				req:         entity.RequestProductUpdate{Name: "new name"},
			},
			want: want{err: srvTargetMethodErr},
			prepare: func(args args) {
				existingProduct := entity.Product{GUID: args.productGUID}

				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return([]entity.Product{existingProduct}, nil).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{}, nil).
					Once()

				s.productRepo.EXPECT().
					Update(s.ctx, mock.MatchedBy(func(product entity.Product) bool {
						return product.GUID == args.productGUID && product.Name == args.req.Name
					})).
					Return(srvTargetMethodErr).
					Once()
			},
		},
		{name: "duplicate name",
			args: args{
				productGUID: uuid.Must(uuid.NewV4()),
				req:         entity.RequestProductUpdate{Name: *testutil.PtrString("new name")},
			},
			want: want{err: entity.ErrAlreadyExists},
			prepare: func(args args) {
				existingProduct := newProductFixture()
				existingProduct.GUID = args.productGUID
				duplicateProduct := newProductFixture()
				duplicateProduct.Name = args.req.Name

				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return([]entity.Product{existingProduct}, nil).
					Once()

				s.productRepo.EXPECT().
					List(s.ctx, &args.req.Name, (*uuid.UUID)(nil)).
					Return([]entity.Product{duplicateProduct}, nil).
					Once()
			},
		},
		{name: "category not found",
			args: args{
				productGUID: uuid.Must(uuid.NewV4()),
				req: entity.RequestProductUpdate{
					CategoryGUID: uuid.Must(uuid.NewV4()),
				},
			},
			want: want{err: entity.ErrNotFound},
			prepare: func(args args) {
				existingProduct := entity.Product{GUID: args.productGUID}

				s.productRepo.EXPECT().
					InsideTx(s.ctx, mock.AnythingOfType("func(context.Context) error")).
					RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
						return fn(ctx)
					}).
					Once()

				s.productRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.productGUID}).
					Return([]entity.Product{existingProduct}, nil).
					Once()

				s.categoryRepo.EXPECT().
					GetByGUIDs(s.ctx, []uuid.UUID{args.req.CategoryGUID}).
					Return([]entity.Category{}, nil).
					Once()
			},
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			tc.prepare(tc.args)

			res, err := s.srv.Update(s.ctx, tc.args.productGUID, tc.args.req)

			if tc.want.err != nil {
				s.Equal(entity.Product{}, res)
				s.ErrorIs(err, tc.want.err)
				return
			}

			s.NoError(err)
			s.Equal(tc.want.product.Name, res.Name)
			s.Equal(tc.want.product.GUID, res.GUID)
			s.Equal(*tc.want.product.Description, *res.Description)
			s.Equal(tc.want.product.Price, res.Price)
			s.Equal(tc.want.product.CategoryGUID, res.CategoryGUID)
			s.True(res.UpdatedAt.After(time.Time{}))
		})
	}
}
