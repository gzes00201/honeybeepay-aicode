import { ComponentFixture } from '@angular/core/testing';
import { DebugElement } from '@angular/core';
import { By } from '@angular/platform-browser';

/**
 * 測試工具類別
 * 提供常用的測試輔助方法
 */
export class TestHelpers {
  /**
   * 獲取組件中的元素
   */
  static getElement<T>(fixture: ComponentFixture<T>, selector: string): DebugElement | null {
    return fixture.debugElement.query(By.css(selector));
  }

  /**
   * 獲取組件中的所有元素
   */
  static getElements<T>(fixture: ComponentFixture<T>, selector: string): DebugElement[] {
    return fixture.debugElement.queryAll(By.css(selector));
  }

  /**
   * 獲取元素的文本內容
   */
  static getElementText<T>(fixture: ComponentFixture<T>, selector: string): string {
    const element = this.getElement(fixture, selector);
    return element ? element.nativeElement.textContent.trim() : '';
  }

  /**
   * 點擊元素
   */
  static clickElement<T>(fixture: ComponentFixture<T>, selector: string): void {
    const element = this.getElement(fixture, selector);
    if (element) {
      element.nativeElement.click();
      fixture.detectChanges();
    }
  }

  /**
   * 設置輸入框的值
   */
  static setInputValue<T>(fixture: ComponentFixture<T>, selector: string, value: string): void {
    const element = this.getElement(fixture, selector);
    if (element) {
      element.nativeElement.value = value;
      element.nativeElement.dispatchEvent(new Event('input'));
      fixture.detectChanges();
    }
  }

  /**
   * 檢查元素是否存在
   */
  static hasElement<T>(fixture: ComponentFixture<T>, selector: string): boolean {
    return this.getElement(fixture, selector) !== null;
  }

  /**
   * 檢查元素是否可見
   */
  static isElementVisible<T>(fixture: ComponentFixture<T>, selector: string): boolean {
    const element = this.getElement(fixture, selector);
    if (!element) return false;
    
    const style = window.getComputedStyle(element.nativeElement);
    return style.display !== 'none' && style.visibility !== 'hidden';
  }

  /**
   * 等待異步操作完成
   */
  static async waitForAsync(fixture: ComponentFixture<any>): Promise<void> {
    await fixture.whenStable();
    fixture.detectChanges();
  }

  /**
   * 觸發事件
   */
  static triggerEvent<T>(fixture: ComponentFixture<T>, selector: string, eventName: string): void {
    const element = this.getElement(fixture, selector);
    if (element) {
      element.nativeElement.dispatchEvent(new Event(eventName));
      fixture.detectChanges();
    }
  }
}

/**
 * Mock 數據工廠
 */
export class MockDataFactory {
  /**
   * 創建員工 Mock 數據
   */
  static createEmployee(overrides: Partial<any> = {}): any {
    return {
      id: 1,
      name: 'John Doe',
      email: 'john@example.com',
      position: 'Developer',
      department: 'IT',
      hire_date: '2024-01-01',
      ...overrides
    };
  }

  /**
   * 創建員工列表 Mock 數據
   */
  static createEmployeeList(count: number = 2): any[] {
    return Array.from({ length: count }, (_, index) => 
      this.createEmployee({
        id: index + 1,
        name: `Employee ${index + 1}`,
        email: `employee${index + 1}@example.com`
      })
    );
  }

  /**
   * 創建薪資 Mock 數據
   */
  static createSalary(overrides: Partial<any> = {}): any {
    return {
      id: 1,
      employee_id: 1,
      employee: { id: 1, name: 'John Doe' },
      amount: 50000,
      currency: 'TWD',
      pay_period: 'monthly',
      pay_date: '2024-01-31',
      status: 'paid',
      ...overrides
    };
  }

  /**
   * 創建薪資列表 Mock 數據
   */
  static createSalaryList(count: number = 2): any[] {
    return Array.from({ length: count }, (_, index) => 
      this.createSalary({
        id: index + 1,
        employee_id: index + 1,
        employee: { id: index + 1, name: `Employee ${index + 1}` },
        amount: 50000 + (index * 10000),
        status: index % 2 === 0 ? 'paid' : 'pending'
      })
    );
  }

  /**
   * 創建 API 響應 Mock 數據
   */
  static createApiResponse(data: any[] = [], overrides: Partial<any> = {}): any {
    return {
      data,
      message: 'Success',
      status: 'ok',
      ...overrides
    };
  }
}

/**
 * 測試常量
 */
export const TEST_CONSTANTS = {
  TIMEOUTS: {
    SHORT: 1000,
    MEDIUM: 3000,
    LONG: 5000
  },
  
  SELECTORS: {
    LOADING_SPINNER: '.mat-spinner',
    ERROR_MESSAGE: '.error-message',
    SUCCESS_MESSAGE: '.success-message',
    TABLE_ROW: 'tr',
    BUTTON: 'button',
    INPUT: 'input'
  },
  
  MESSAGES: {
    LOADING: '載入中...',
    ERROR: '發生錯誤',
    SUCCESS: '操作成功'
  }
};