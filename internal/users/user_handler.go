package users

import (
	"net/http"

	"github.com/atul-engineer/go-microservices-training/internal/servers"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	s *servers.Server
}

func NewUserHandler(s *servers.Server) *UserHandler {
	return &UserHandler{s: s}
}

func (h *UserHandler) RegisterRoutes() {
	userGroup := h.s.Router.Group("/users")
	{
		userGroup.GET("/", h.GetUsers) // List all users
		//userGroup.POST("/", h.CreateUsers)
	}
}


func (h *UserHandler) GetUsers(c *gin.Context){
	var users []User
	user := User{
		Id: 1,
		Name: "Joe",
		Age: 34,
		Address: "NY",
		Details: UserDetails{
			Phone: "98888888",
		},
	}
	for i := range 10 {
		i += 1
		user.Id = i
		users = append(users, user)
	}

	c.JSON(http.StatusOK, users)
}