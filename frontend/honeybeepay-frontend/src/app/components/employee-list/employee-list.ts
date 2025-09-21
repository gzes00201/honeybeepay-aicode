import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatTableModule } from '@angular/material/table';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBarModule, MatSnackBar } from '@angular/material/snack-bar';
import { MatDialogModule, MatDialog } from '@angular/material/dialog';
import { MatHeaderCell, MatCell, MatHeaderRow, MatRow } from '@angular/material/table';
import { ApiService } from '../../services/api';

// 員工資料介面
export interface Employee {
  id: number;           // 員工 ID
  name: string;         // 姓名
  email: string;        // 電子郵件
  position: string;     // 職位
  department: string;   // 部門
  hire_date: string;    // 入職日期
}

// 員工列表組件
// 顯示員工列表並提供 CRUD 操作功能
@Component({
  selector: 'app-employee-list',
  standalone: true,
  imports: [CommonModule, MatTableModule, MatButtonModule, MatIconModule, MatProgressSpinnerModule, MatSnackBarModule, MatDialogModule, MatHeaderCell, MatCell, MatHeaderRow, MatRow],
  templateUrl: './employee-list.html',
  styleUrls: ['./employee-list.scss']
})
export class EmployeeListComponent implements OnInit {
  // 表格顯示的欄位
  displayedColumns: string[] = ['name', 'email', 'position', 'department', 'actions'];
  // 員工資料陣列
  employees: Employee[] = [];
  // 載入狀態
  isLoading = true;
  hasError = false;

  constructor(
    private apiService: ApiService,
    private snackBar: MatSnackBar,
    private dialog: MatDialog
  ) {}

  // 組件初始化
  ngOnInit() {
    this.loadEmployees();
  }

  // 載入員工資料
  private loadEmployees() {
    this.isLoading = true;
    this.hasError = false;

    this.apiService.getEmployees().subscribe({
      next: (response) => {
        this.employees = response?.data || [];
        this.isLoading = false;
        this.showMessage('員工資料載入成功', 'success');
      },
      error: (error) => {
        console.error('載入員工資料失敗:', error);
        this.hasError = true;
        this.isLoading = false;
        this.showMessage('載入員工資料失敗', 'error');
        // 載入失敗時使用空陣列
        this.employees = [];
      }
    });
  }

  // 新增員工
  addEmployee() {
    // TODO: 實現新增員工功能 - 可以打開對話框
    this.showMessage('新增員工功能開發中...', 'info');

  }

  // 編輯員工
  editEmployee(employee: Employee) {
    // TODO: 實現編輯員工功能 - 可以打開編輯對話框
    this.showMessage(`編輯員工: ${employee.name}`, 'info');
  }

  // 刪除員工
  deleteEmployee(employee: Employee) {
    if (confirm(`確定要刪除員工 "${employee.name}" 嗎？`)) {
      this.apiService.deleteEmployee(employee.id).subscribe({
        next: (response) => {
          this.showMessage('員工刪除成功', 'success');
          // 重新載入員工列表
          this.loadEmployees();
        },
        error: (error) => {
          console.error('刪除員工失敗:', error);
          this.showMessage('刪除員工失敗', 'error');
        }
      });
    }
  }

  // 重新載入員工資料
  refreshEmployees() {
    this.loadEmployees();
  }

  // 顯示訊息
  private showMessage(message: string, type: 'success' | 'error' | 'info' = 'info') {

    this.snackBar.open(message, '關閉', {
      duration: 30000,
      horizontalPosition: 'center',
      verticalPosition: 'top',
      panelClass: [`snackbar-${type}`]
    });
  }
}