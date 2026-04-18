package route

import (
	"net/http"

	"github.com/diftappdev/libpackage/adminshield"
	"github.com/gin-gonic/gin"

	httpadapter "dift_userinfo_go/user-order-history/internal/adapter/http"
	httpport "dift_userinfo_go/user-order-history/internal/interface/http"
)

// RegisterOrderRoutes ทำหน้าที่ wire HTTP routes เท่านั้น
func RegisterOrderRoutes(
	r *gin.Engine,
	querySvc httpport.OrderQueryService,
) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	handler := httpadapter.NewOrderHandler(querySvc)

	api := r.Group("/api")
	{
		api.GET("/users/:id/orders", handler.GetOrders)
	}

	admin := r.Group("/api/v1/admin", adminshield.GinRequireRoles("SUPER_ADMIN", "ADMIN", "EDITOR", "VIEWER"))
	{
		admin.GET("/user-orders/:id", handler.GetOrders)
		admin.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "user-order-history", "admin": true})
		})
	}
}
