package handler

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"example.com/architecture-handbook/internal/adapter/in/http/dto"
	inport "example.com/architecture-handbook/internal/core/port/in"
	"example.com/architecture-handbook/internal/pkg/apperror"
	"example.com/architecture-handbook/internal/pkg/httpresponse"
	appLog "example.com/architecture-handbook/internal/pkg/logger"
)

type UserController struct {
	userUseCase inport.UserUseCase
}

func NewUserController(userUseCase inport.UserUseCase) *UserController {
	return &UserController{userUseCase: userUseCase}
}

func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if err := decodeJSON(http.MaxBytesReader(w, r.Body, 1<<20), &req); err != nil {
		fail(w, r, err)
		return
	}
	u, err := c.userUseCase.CreateUser(r.Context(), req.ToCommand())
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/users/"+strconv.Itoa(u.ID))
	body := httpresponse.Body{Message: "User created", Result: dto.ToUserResponse(u)}
	httpresponse.Respond(w, r, http.StatusCreated, body)
}

func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fail(w, r, apperror.Fail(apperror.Invalid, "invalid_user_id", "Invalid user ID"))
		return
	}
	u, err := c.userUseCase.GetUser(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	body := httpresponse.Body{Message: "User retrieved", Result: dto.ToUserResponse(u)}
	httpresponse.Respond(w, r, http.StatusOK, body)
}

func (c *UserController) ListUsers(w http.ResponseWriter, r *http.Request) {
	offset, offsetErr := strconv.Atoi(cmp.Or(r.URL.Query().Get("offset"), "0"))
	limit, limitErr := strconv.Atoi(cmp.Or(r.URL.Query().Get("limit"), "0"))
	if offsetErr != nil || limitErr != nil {
		fail(w, r, apperror.Fail(apperror.Invalid, "invalid_page", "Invalid page"))
		return
	}
	q := inport.ListUsersQuery{Offset: offset, Limit: limit} // Normalize owns defaults and bounds
	page, err := c.userUseCase.ListUsers(r.Context(), q)
	if err != nil {
		fail(w, r, err)
		return
	}
	body := httpresponse.Body{Message: "Users retrieved", Result: dto.ToUserListResponse(page)}
	httpresponse.Respond(w, r, http.StatusOK, body)
}

func decodeJSON(body io.Reader, dst any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(dst) != nil || decoder.Decode(&struct{}{}) != io.EOF {
		return apperror.Fail(apperror.Invalid, "invalid_json", "Invalid JSON body")
	}
	return nil
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() != nil {
		return // the request itself is canceled or expired: send no response
	}
	appLog.SetError(r.Context(), err) // the logging middleware writes it once
	status, message := httpStatus(err)
	httpresponse.Respond(w, r, status, httpresponse.Body{Message: message})
}

var kindStatus = map[apperror.Kind]int{
	apperror.Invalid:     http.StatusBadRequest,
	apperror.NotFound:    http.StatusNotFound,
	apperror.Conflict:    http.StatusConflict,
	apperror.Forbidden:   http.StatusForbidden,
	apperror.Unavailable: http.StatusServiceUnavailable,
}

func httpStatus(err error) (int, string) {
	var appErr *apperror.Error
	if errors.As(err, &appErr) && kindStatus[appErr.Kind] != 0 {
		return kindStatus[appErr.Kind], appErr.Message
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return http.StatusGatewayTimeout, "Request timed out"
	}
	return http.StatusInternalServerError, "Internal server error"
}
