import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatTableModule } from '@angular/material/table';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatHeaderCell, MatCell, MatHeaderRow, MatRow } from '@angular/material/table';

export interface Employee {
  id: number;
  name: string;
}

export interface Salary {
  id: number;
  employee_id: number;
  employee?: Employee;
  amount: number;
  currency: string;
  pay_period: string;
  pay_date: string;
  status: string;
}

@Component({
  selector: 'app-salary-list',
  standalone: true,
  imports: [CommonModule, MatTableModule, MatButtonModule, MatIconModule, MatHeaderCell, MatCell, MatHeaderRow, MatRow],
  templateUrl: './salary-list.html',
  styleUrls: ['./salary-list.scss']
})
export class SalaryListComponent implements OnInit {
  displayedColumns: string[] = ['employee', 'amount', 'pay_period', 'pay_date', 'status', 'actions'];
  salaries: Salary[] = [];

  ngOnInit() {
    this.loadSalaries();
  }

  private loadSalaries() {
    // Mock data for now
    this.salaries = [
      {
        id: 1,
        employee_id: 1,
        employee: { id: 1, name: '張小明' },
        amount: 50000,
        currency: 'TWD',
        pay_period: 'monthly',
        pay_date: '2024-01-31',
        status: 'paid'
      },
      {
        id: 2,
        employee_id: 2,
        employee: { id: 2, name: '李小花' },
        amount: 60000,
        currency: 'TWD',
        pay_period: 'monthly',
        pay_date: '2024-01-31',
        status: 'pending'
      }
    ];
  }

  getStatusText(status: string): string {
    const statusMap: { [key: string]: string } = {
      'pending': '待處理',
      'paid': '已支付',
      'cancelled': '已取消'
    };
    return statusMap[status] || status;
  }

  addSalary() {
    // TODO: Implement add salary functionality
    console.log('Add salary clicked');
  }

  editSalary(salary: Salary) {
    // TODO: Implement edit salary functionality
    console.log('Edit salary:', salary);
  }

  deleteSalary(salary: Salary) {
    // TODO: Implement delete salary functionality
    console.log('Delete salary:', salary);
  }
}