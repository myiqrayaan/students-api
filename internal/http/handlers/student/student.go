package student

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/myiqrayaan/students-api/internal/http/errors"
	"github.com/myiqrayaan/students-api/internal/http/response"
	"github.com/myiqrayaan/students-api/internal/models"
)

func New() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var student models.Student

		if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
			response.SendJson(w, http.StatusBadRequest, response.SendError(err.Error()))
			return
		}
		validate := validator.New()
		err := validate.Struct(student)
		if err != nil {
			resp := errors.ValidationErrors(err)
			response.SendJson(w, http.StatusBadRequest, resp)
			return

		}

		response.SendJson(w, http.StatusCreated, student)

	}
}
