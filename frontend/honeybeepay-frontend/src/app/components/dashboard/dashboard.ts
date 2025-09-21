import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { RouterModule } from '@angular/router';
import { firstValueFrom } from 'rxjs';
import { ApiService } from '../../services/api';

// 儀表板組件
// 顯示系統統計資訊和快速操作按鈕
@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule, MatCardModule, MatButtonModule, MatIconModule, MatProgressSpinnerModule, RouterModule],
  templateUrl: './dashboard.html',
  styleUrls: ['./dashboard.scss']
})
export class DashboardComponent implements OnInit {
  // 統計數據屬性
  employeeCount = 0;      // 員工總數
  totalSalary = 0;        // 本月薪資總額
  pendingSalaries = 0;    // 待處理薪資數量
  
  // 載入狀態
  isLoading = true;       // 是否正在載入
  hasError = false;       // 是否有錯誤

  constructor(private apiService: ApiService) {}

  // 組件初始化
  ngOnInit() {
    this.loadDashboardData();
  }

  // 載入儀表板數據
  private loadDashboardData() {
    this.isLoading = true;
    this.hasError = false;

    // 並行載入所有統計數據
    Promise.all([
      this.loadEmployeeCount(),
      this.loadSalaryData()
    ]).then(() => {
      this.isLoading = false;
    }).catch((error) => {
      console.error('載入儀表板數據失敗:', error);
      this.hasError = true;
      this.isLoading = false;
      // 載入失敗時使用預設值
      this.loadDefaultData();
    });
  }

  // 載入員工總數
  private async loadEmployeeCount(): Promise<void> {
    try {
      const response = await firstValueFrom(this.apiService.getEmployees());
      this.employeeCount = response?.data?.length || 0;
    } catch (error) {
      console.error('載入員工數據失敗:', error);
      this.employeeCount = 0;
    }
  }

  // 載入薪資數據
  private async loadSalaryData(): Promise<void> {
    try {
      const response = await firstValueFrom(this.apiService.getSalaries());
      const salaries = response?.data || [];
      
      // 計算本月薪資總額
      this.totalSalary = salaries.reduce((sum: number, salary: any) => {
        return sum + (salary.amount || 0);
      }, 0);
      
      // 計算待處理薪資數量
      this.pendingSalaries = salaries.filter((salary: any) => 
        salary.status === 'pending'
      ).length;
    } catch (error) {
      console.error('載入薪資數據失敗:', error);
      this.totalSalary = 0;
      this.pendingSalaries = 0;
    }
  }

  // 載入預設數據（當 API 失敗時）
  private loadDefaultData() {
    this.employeeCount = 0;
    this.totalSalary = 0;
    this.pendingSalaries = 0;
  }

  // 重新載入數據
  refreshData() {
    this.loadDashboardData();
  }
}