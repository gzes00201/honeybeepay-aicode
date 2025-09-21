package routes

import (
	"github.com/gin-gonic/gin"
	"honeybeepay-backend/controllers"
)

// SetupRoutes 設定所有 API 路由
// 將路由分組並綁定到對應的控制器函數
func SetupRoutes(r *gin.Engine) {
	// API v1 版本分組
	v1 := r.Group("/api/v1")
	{
		// 健康檢查端點
		v1.GET("/health", controllers.HealthCheck)
		
		// 員工管理路由分組
		employees := v1.Group("/employees")
		{
			employees.GET("", controllers.GetEmployees)        // 獲取所有員工
			employees.GET("/:id", controllers.GetEmployee)     // 獲取特定員工
			employees.POST("", controllers.CreateEmployee)     // 創建新員工
			employees.PUT("/:id", controllers.UpdateEmployee)  // 更新員工資訊
			employees.DELETE("/:id", controllers.DeleteEmployee) // 刪除員工
		}
		
		// 薪資管理路由分組
		salaries := v1.Group("/salaries")
		{
			salaries.GET("", controllers.GetSalaries)        // 獲取所有薪資記錄
			salaries.GET("/:id", controllers.GetSalary)     // 獲取特定薪資記錄
			salaries.POST("", controllers.CreateSalary)     // 創建新薪資記錄
			salaries.PUT("/:id", controllers.UpdateSalary)  // 更新薪資記錄
			salaries.DELETE("/:id", controllers.DeleteSalary) // 刪除薪資記錄
		}
	}
}