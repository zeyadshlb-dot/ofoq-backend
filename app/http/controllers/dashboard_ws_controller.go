package controllers

import (
	"goravel/app/services/realtime"

	"github.com/goravel/framework/contracts/http"
)

type DashboardWsController struct {
}

func NewDashboardWsController() *DashboardWsController {
	return &DashboardWsController{}
}

// Connect
// @Summary Connect to real-time dashboard WebSocket
// @Description Upgrade connection to WebSocket for receiving real-time notifications about the instructor's tenant (e.g., student subscriptions, AI wallet balance alerts). The authentication is done via `token` query parameter.
// @Tags Dashboard
// @Param token query string true "Instructor JWT Token for authentication"
// @Success 101 {string} string "Switching Protocols"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Router /instructor/ws [get]
func (c *DashboardWsController) Connect(ctx http.Context) http.Response {
	return realtime.ServeWS(ctx)
}
