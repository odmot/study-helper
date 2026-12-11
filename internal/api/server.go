package api

import (
	"net/http"
)

type StudyHelper struct {}

func NewStudyHelper() *StudyHelper {
	return &StudyHelper{}
}

// (POST /auth/login)
func (StudyHelper) Login(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

// (POST /auth/signup)
func (StudyHelper) Signup(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

// (GET /categories)
func (StudyHelper) GetCategories(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

// (POST /categories)
func (StudyHelper) AddCategories(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

// (DELETE /categories/{id})
func (StudyHelper) DeleteCategory(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (GET /categories/{id})
func (StudyHelper) GetCategory(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (PUT /categories/{id})
func (StudyHelper) UpdateCategory(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (GET /tags)
func (StudyHelper) GetTags(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

// (POST /tags)
func (StudyHelper) AddTags(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

// (DELETE /tags/{id})
func (StudyHelper) DeleteTag(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (GET /tags/{id})
func (StudyHelper) GetTag(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (PUT /tags/{id})
func (StudyHelper) UpdateTag(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (DELETE /task/{id})
func (StudyHelper) DeleteTask(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (GET /task/{id})
func (StudyHelper) GetTask(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (POST /task/{id})
func (StudyHelper) AddTask(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}

// (PUT /task/{id})
func (StudyHelper) UpdateTask(w http.ResponseWriter, r *http.Request, id int) {
	panic("not implemented")
}
