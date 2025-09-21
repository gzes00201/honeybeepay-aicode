import { Routes } from '@angular/router';
import { DashboardComponent } from './components/dashboard/dashboard';
import { EmployeeListComponent } from './components/employee-list/employee-list';
import { SalaryListComponent } from './components/salary-list/salary-list';

// 應用程式路由配置
// 定義所有頁面的路由規則
export const routes: Routes = [
  { path: '', redirectTo: '/dashboard', pathMatch: 'full' },  // 根路徑重定向到儀表板
  { path: 'dashboard', component: DashboardComponent },   // 儀表板頁面
  { path: 'employees', component: EmployeeListComponent },  // 員工管理頁面
  { path: 'salaries', component: SalaryListComponent },     // 薪資管理頁面
  { path: '**', redirectTo: '/dashboard' }                  // 404 頁面重定向到儀表板
];