import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

// API 基礎 URL (使用代理，不需要完整 URL)
const API_BASE_URL = '/api/v1';

// API 服務類別
// 提供與後端 API 通訊的所有方法
@Injectable({
  providedIn: 'root'
})
export class ApiService {
  constructor(private http: HttpClient) {}

  // ========== 員工相關 API ==========
  
  // 獲取所有員工
  getEmployees(): Observable<any> {
    return this.http.get(`${API_BASE_URL}/employees`);
  }

  // 根據 ID 獲取特定員工
  getEmployee(id: number): Observable<any> {
    return this.http.get(`${API_BASE_URL}/employees/${id}`);
  }

  // 創建新員工
  createEmployee(employee: any): Observable<any> {
    return this.http.post(`${API_BASE_URL}/employees`, employee);
  }

  // 更新員工資訊
  updateEmployee(id: number, employee: any): Observable<any> {
    return this.http.put(`${API_BASE_URL}/employees/${id}`, employee);
  }

  // 刪除員工
  deleteEmployee(id: number): Observable<any> {
    return this.http.delete(`${API_BASE_URL}/employees/${id}`);
  }

  // ========== 薪資相關 API ==========
  
  // 獲取所有薪資記錄
  getSalaries(): Observable<any> {
    return this.http.get(`${API_BASE_URL}/salaries`);
  }

  // 根據 ID 獲取特定薪資記錄
  getSalary(id: number): Observable<any> {
    return this.http.get(`${API_BASE_URL}/salaries/${id}`);
  }

  // 創建新薪資記錄
  createSalary(salary: any): Observable<any> {
    return this.http.post(`${API_BASE_URL}/salaries`, salary);
  }

  // 更新薪資記錄
  updateSalary(id: number, salary: any): Observable<any> {
    return this.http.put(`${API_BASE_URL}/salaries/${id}`, salary);
  }

  // 刪除薪資記錄
  deleteSalary(id: number): Observable<any> {
    return this.http.delete(`${API_BASE_URL}/salaries/${id}`);
  }

  // ========== 系統相關 API ==========
  
  // 健康檢查
  healthCheck(): Observable<any> {
    return this.http.get(`${API_BASE_URL}/health`);
  }
}