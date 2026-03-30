package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"

	"bitbucket.org/kenasvarghese/ke_va/internal/constants"
	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	"bitbucket.org/kenasvarghese/ke_va/internal/logger"
	handler "bitbucket.org/kenasvarghese/ke_va/internal/user/handler"
	mocks "bitbucket.org/kenasvarghese/ke_va/mocks"
)

func TestHandler(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "UserHandler Suite")
}

var _ = Describe("UserHandler", func() {
	var (
		router  *chi.Mux
		req     *http.Request
		res     *httptest.ResponseRecorder
		server  *httptest.Server
		service *mocks.Service
		ctx     context.Context
	)

	BeforeEach(func() {
		router = chi.NewRouter()
		server = httptest.NewServer(router)
		res = httptest.NewRecorder()
		service = new(mocks.Service)
		handler.NewUserHandler(router, service)
		logger := logger.GetLogger(logger.LogConfig{
			Level: "debug",
		})
		ctx = context.WithValue(context.Background(), constants.LoggerContextKey, logger)

	})
	AfterEach(func() {
		server.Close()
	})

	Context("GetProfile", func() {
		When("claims are missing", func() {
			BeforeEach(func() {
				req = httptest.NewRequest(http.MethodGet, "/profile", nil).WithContext(ctx)
				router.ServeHTTP(res, req)

			})
			It("should return 401", func() {
				Expect(res.Code).To(Equal(http.StatusUnauthorized))
			})
		})
		When("failed to get user profile", func() {
			BeforeEach(func() {
				testClaims := &domain.AuthClaims{
					UserID: 1,
				}
				ctx = context.WithValue(ctx, constants.UserContextKey, testClaims)
				service.On("GetUser", mock.Anything, testClaims.UserID).Return(nil, domain.ErrUserNotFound)
				req = httptest.NewRequest(http.MethodGet, "/profile", nil).WithContext(ctx)
				router.ServeHTTP(res, req)
			})
			It("should return 404", func() {
				Expect(res.Code).To(Equal(http.StatusInternalServerError))
			})
		})
		When("user profile is fetched successfully", func() {
			BeforeEach(func() {
				testClaims := &domain.AuthClaims{
					UserID: 1,
				}
				ctx = context.WithValue(ctx, constants.UserContextKey, testClaims)
				user := &domain.User{
					ID:    1,
					Email: "[EMAIL_ADDRESS]",
				}
				service.On("GetUser", mock.Anything, testClaims.UserID).Return(user, nil)
				req = httptest.NewRequest(http.MethodGet, "/profile", nil).WithContext(ctx)
				router.ServeHTTP(res, req)
			})
			It("should return 200", func() {
				Expect(res.Code).To(Equal(http.StatusOK))
			})
		})
	})
	Context("UpdateProfile", func() {
		When("claims are missing", func() {
			BeforeEach(func() {
				req = httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(`{
					"email": "[EMAIL_ADDRESS]",
					"name": "John Doe"
				}`)).WithContext(ctx)
				router.ServeHTTP(res, req)

			})
			It("should return 401", func() {
				Expect(res.Code).To(Equal(http.StatusUnauthorized))
			})
		})
		When("invalid request body", func() {
			BeforeEach(func() {
				testClaims := &domain.AuthClaims{
					UserID:       1,
					IsGoogleUser: true,
					Email:        "[EMAIL_ADDRESS]",
				}
				ctx = context.WithValue(ctx, constants.UserContextKey, testClaims)
				req = httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(`{
					"email": 
					"name": "John Doe"
				}`)).WithContext(ctx)
				router.ServeHTTP(res, req)
			})
			It("should return 400", func() {
				Expect(res.Code).To(Equal(http.StatusBadRequest))
			})
		})
		When("google user tries to update email", func() {
			BeforeEach(func() {
				testClaims := &domain.AuthClaims{
					UserID:       1,
					IsGoogleUser: true,
					Email:        "[EMAIL_ADDRESS]",
				}
				ctx = context.WithValue(ctx, constants.UserContextKey, testClaims)
				req = httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(`{
					"email": "[NEW_EMAIL]",
					"name": "John Doe"
				}`)).WithContext(ctx)
				router.ServeHTTP(res, req)
			})
			It("should return 400", func() {
				Expect(res.Code).To(Equal(http.StatusBadRequest))
			})
		})
		When("failed to update profile", func() {
			BeforeEach(func() {
				testClaims := &domain.AuthClaims{
					UserID:       1,
					IsGoogleUser: true,
					Email:        "[EMAIL_ADDRESS]",
				}
				ctx = context.WithValue(ctx, constants.UserContextKey, testClaims)
				service.On("UpdateProfile", mock.Anything, testClaims.UserID, mock.Anything).Return(errors.New("failed to update profile"))
				req = httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(`{
					"email": "[EMAIL_ADDRESS]",
					"name": "John Doe"
				}`)).WithContext(ctx)
				router.ServeHTTP(res, req)
			})
			It("should return 500", func() {
				Expect(res.Code).To(Equal(http.StatusInternalServerError))
			})
		})
		When("user not found from service", func() {
			BeforeEach(func() {
				testClaims := &domain.AuthClaims{
					UserID:       1,
					IsGoogleUser: true,
					Email:        "[EMAIL_ADDRESS]",
				}
				ctx = context.WithValue(ctx, constants.UserContextKey, testClaims)
				service.On("UpdateProfile", mock.Anything, testClaims.UserID, mock.Anything).Return(domain.ErrUserNotFound)
				req = httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(`{
					"email": "[EMAIL_ADDRESS]",
					"name": "John Doe"
				}`)).WithContext(ctx)
				router.ServeHTTP(res, req)
			})
			It("should return 404", func() {
				Expect(res.Code).To(Equal(http.StatusNotFound))
			})
		})
		When(" email cannot be changed for google user from service", func() {
			BeforeEach(func() {
				testClaims := &domain.AuthClaims{
					UserID:       1,
					IsGoogleUser: true,
					Email:        "[EMAIL_ADDRESS]",
				}
				ctx = context.WithValue(ctx, constants.UserContextKey, testClaims)
				service.On("UpdateProfile", mock.Anything, testClaims.UserID, mock.Anything).Return(domain.ErrUserCannotUpdateEmail)
				req = httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(`{
					"email": "[EMAIL_ADDRESS]",
					"name": "John Doe"
				}`)).WithContext(ctx)
				router.ServeHTTP(res, req)
			})
			It("should return 400", func() {
				Expect(res.Code).To(Equal(http.StatusBadRequest))
			})
		})

		When("user profile is updated successfully", func() {
			BeforeEach(func() {
				testClaims := &domain.AuthClaims{
					UserID:       1,
					IsGoogleUser: true,
					Email:        "[EMAIL_ADDRESS]",
				}
				ctx = context.WithValue(ctx, constants.UserContextKey, testClaims)
				service.On("UpdateProfile", mock.Anything, testClaims.UserID, mock.Anything).Return(nil)
				req = httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(`{
					"email": "[EMAIL_ADDRESS]",
					"name": "John Doe"
				}`)).WithContext(ctx)
				router.ServeHTTP(res, req)
			})
			It("should return 200", func() {
				Expect(res.Code).To(Equal(http.StatusOK))
			})
		})

	})
})
