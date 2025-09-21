package seed

import (
	"fmt"
	"log"
	"time"

	"honeybeepay-backend/config"
	"honeybeepay-backend/models"
)

// SeedData 初始化預設的開發資料
func SeedData() {
	log.Println("開始初始化預設資料...")

	// 創建員工資料
	employees := []models.Employee{
		{
			Name:       "張小明",
			Email:      "zhang.xiaoming@honeybee.com",
			Position:   "軟體工程師",
			Department: "技術部",
			HireDate:   time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			Name:       "李小花",
			Email:      "li.xiaohua@honeybee.com",
			Position:   "產品經理",
			Department: "產品部",
			HireDate:   time.Date(2023, 3, 20, 0, 0, 0, 0, time.UTC),
		},
		{
			Name:       "王大華",
			Email:      "wang.dahua@honeybee.com",
			Position:   "UI/UX 設計師",
			Department: "設計部",
			HireDate:   time.Date(2023, 2, 10, 0, 0, 0, 0, time.UTC),
		},
		{
			Name:       "陳小美",
			Email:      "chen.xiaomei@honeybee.com",
			Position:   "會計師",
			Department: "財務部",
			HireDate:   time.Date(2023, 4, 5, 0, 0, 0, 0, time.UTC),
		},
		{
			Name:       "林志強",
			Email:      "lin.zhiqiang@honeybee.com",
			Position:   "專案經理",
			Department: "專案管理部",
			HireDate:   time.Date(2023, 1, 8, 0, 0, 0, 0, time.UTC),
		},
		{
			Name:       "黃雅婷",
			Email:      "huang.yating@honeybee.com",
			Position:   "行銷專員",
			Department: "行銷部",
			HireDate:   time.Date(2023, 5, 12, 0, 0, 0, 0, time.UTC),
		},
		{
			Name:       "劉建國",
			Email:      "liu.jianguo@honeybee.com",
			Position:   "資深工程師",
			Department: "技術部",
			HireDate:   time.Date(2022, 11, 3, 0, 0, 0, 0, time.UTC),
		},
		{
			Name:       "吳淑芬",
			Email:      "wu.shufen@honeybee.com",
			Position:   "人資專員",
			Department: "人力資源部",
			HireDate:   time.Date(2023, 6, 18, 0, 0, 0, 0, time.UTC),
		},
	}

	// 創建員工記錄
	for _, employee := range employees {
		if err := config.DB.Create(&employee).Error; err != nil {
			log.Printf("創建員工失敗: %v", err)
		} else {
			log.Printf("創建員工成功: %s (%s)", employee.Name, employee.Email)
		}
	}

	// 獲取所有員工 ID 用於創建薪資記錄
	var allEmployees []models.Employee
	config.DB.Find(&allEmployees)

	// 創建薪資資料
	salaries := []models.Salary{
		{
			EmployeeID: allEmployees[0].ID,
			Amount:     55000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[1].ID,
			Amount:     65000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[2].ID,
			Amount:     48000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[3].ID,
			Amount:     42000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[4].ID,
			Amount:     58000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[5].ID,
			Amount:     45000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[6].ID,
			Amount:     75000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[7].ID,
			Amount:     40000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		// 2月份薪資 (部分已支付，部分待處理)
		{
			EmployeeID: allEmployees[0].ID,
			Amount:     55000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[1].ID,
			Amount:     65000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
			Status:     "paid",
		},
		{
			EmployeeID: allEmployees[2].ID,
			Amount:     48000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
			Status:     "pending",
		},
		{
			EmployeeID: allEmployees[3].ID,
			Amount:     42000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
			Status:     "pending",
		},
		{
			EmployeeID: allEmployees[4].ID,
			Amount:     58000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
			Status:     "pending",
		},
		// 3月份薪資 (全部待處理)
		{
			EmployeeID: allEmployees[0].ID,
			Amount:     55000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC),
			Status:     "pending",
		},
		{
			EmployeeID: allEmployees[1].ID,
			Amount:     65000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC),
			Status:     "pending",
		},
		{
			EmployeeID: allEmployees[2].ID,
			Amount:     48000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			PayDate:    time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC),
			Status:     "pending",
		},
	}

	// 創建薪資記錄
	for _, salary := range salaries {
		if err := config.DB.Create(&salary).Error; err != nil {
			log.Printf("創建薪資記錄失敗: %v", err)
		} else {
			log.Printf("創建薪資記錄成功: 員工ID %d, 金額 %s %s", salary.EmployeeID, salary.Currency, fmt.Sprintf("%.0f", salary.Amount))
		}
	}

	log.Println("預設資料初始化完成！")
	log.Printf("創建了 %d 個員工和 %d 筆薪資記錄", len(employees), len(salaries))
}