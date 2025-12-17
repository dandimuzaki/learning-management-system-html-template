package handler

import (
	"html/template"
	"session-17/service"
)

type UserHandler struct {
	UserService service.UserService
	Templates *template.Template
}

func NewUserHandler(templates *template.Template, userService service.UserService) UserHandler {
	return UserHandler{
		UserService: userService,
		Templates: templates,
	}
}