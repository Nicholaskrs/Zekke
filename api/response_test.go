package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"template-go/base/constants"

	"github.com/gin-gonic/gin"
)

type bindTestReq struct {
	Name string `json:"name" binding:"required"`
}

func bind(t *testing.T, body string) (*httptest.ResponseRecorder, Response) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	req := bindTestReq{}
	if err := c.ShouldBind(&req); err != nil {
		ReturnBindError(c, "thing", constants.MethodCreate, &req, err, "trace")
	} else {
		t.Fatalf("expected a bind error for body %q", body)
	}

	var resp Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return w, resp
}

func TestReturnBindError_MalformedBodyIs400WithoutParserDetails(t *testing.T) {
	w, resp := bind(t, `{"name": `)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	if resp.Message != "create thing failed: invalid request body" {
		t.Fatalf("message = %q", resp.Message)
	}
}

func TestReturnBindError_ValidationErrorIs422WithFields(t *testing.T) {
	w, resp := bind(t, `{}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", w.Code)
	}
	if len(resp.ValidationErrors) != 1 || resp.ValidationErrors[0].Field != "name" {
		t.Fatalf("validation errors = %+v", resp.ValidationErrors)
	}
}

func TestReturnResponse_FailureNeverSentAsSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	ReturnResponse(c, "thing", constants.MethodGet, nil, "something went wrong", 0, "trace")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
}
