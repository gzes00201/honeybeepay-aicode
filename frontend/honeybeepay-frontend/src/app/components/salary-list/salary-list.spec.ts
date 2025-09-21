import { ComponentFixture, TestBed } from '@angular/core/testing';
import { HttpClientTestingModule } from '@angular/common/http/testing';
import { SalaryListComponent, Salary, Employee } from './salary-list';

describe('薪資列表組件', () => {
  let component: SalaryListComponent;
  let fixture: ComponentFixture<SalaryListComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [SalaryListComponent, HttpClientTestingModule]
    })
    .compileComponents();

    fixture = TestBed.createComponent(SalaryListComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('應該能夠創建組件', () => {
    expect(component).toBeTruthy();
  });

  it('應該使用預設值初始化', () => {
    expect(component.displayedColumns).toEqual(['employee', 'amount', 'pay_period', 'pay_date', 'status', 'actions']);
    // Note: salaries will be loaded in ngOnInit, so it's not empty after initialization
    expect(component.salaries).toBeDefined();
  });

  describe('組件初始化', () => {
    it('應該在初始化時載入薪資資料', () => {
      spyOn(component, 'loadSalaries' as any);
      component.ngOnInit();
      expect(component['loadSalaries']).toHaveBeenCalled();
    });
  });

  describe('載入薪資資料', () => {
    it('應該能夠載入模擬薪資數據', () => {
      component['loadSalaries']();

      expect(component.salaries).toEqual([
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
      ]);
    });
  });

  describe('狀態文本轉換', () => {
    it('應該能夠為 pending 狀態返回正確的中文文本', () => {
      const result = component.getStatusText('pending');
      expect(result).toBe('待處理');
    });

    it('應該能夠為 paid 狀態返回正確的中文文本', () => {
      const result = component.getStatusText('paid');
      expect(result).toBe('已支付');
    });

    it('應該能夠為 cancelled 狀態返回正確的中文文本', () => {
      const result = component.getStatusText('cancelled');
      expect(result).toBe('已取消');
    });

    it('應該能夠為未知狀態返回原始狀態', () => {
      const result = component.getStatusText('unknown');
      expect(result).toBe('unknown');
    });

    it('應該能夠為空字符串返回原始狀態', () => {
      const result = component.getStatusText('');
      expect(result).toBe('');
    });
  });

  describe('新增薪資', () => {
    it('應該能夠記錄新增薪資訊息', () => {
      spyOn(console, 'log');
      component.addSalary();
      expect(console.log).toHaveBeenCalledWith('Add salary clicked');
    });
  });

  describe('編輯薪資', () => {
    it('應該能夠記錄編輯薪資訊息和薪資數據', () => {
      const mockSalary: Salary = {
        id: 1,
        employee_id: 1,
        employee: { id: 1, name: '張小明' },
        amount: 50000,
        currency: 'TWD',
        pay_period: 'monthly',
        pay_date: '2024-01-31',
        status: 'paid'
      };

      spyOn(console, 'log');
      component.editSalary(mockSalary);
      expect(console.log).toHaveBeenCalledWith('Edit salary:', mockSalary);
    });
  });

  describe('刪除薪資', () => {
    it('應該能夠記錄刪除薪資訊息和薪資數據', () => {
      const mockSalary: Salary = {
        id: 1,
        employee_id: 1,
        employee: { id: 1, name: '張小明' },
        amount: 50000,
        currency: 'TWD',
        pay_period: 'monthly',
        pay_date: '2024-01-31',
        status: 'paid'
      };

      spyOn(console, 'log');
      component.deleteSalary(mockSalary);
      expect(console.log).toHaveBeenCalledWith('Delete salary:', mockSalary);
    });
  });

  describe('組件集成測試', () => {
    it('應該能夠在 ngOnInit 後在模板中顯示薪資數據', () => {
      component.ngOnInit();
      fixture.detectChanges();

      // Check if the component has loaded the mock data
      expect(component.salaries.length).toBe(2);
      expect(component.salaries[0].employee?.name).toBe('張小明');
      expect(component.salaries[1].employee?.name).toBe('李小花');
    });

    it('應該有正確的狀態文本映射', () => {
      component.ngOnInit();
      
      const paidSalary = component.salaries.find(s => s.status === 'paid');
      const pendingSalary = component.salaries.find(s => s.status === 'pending');
      
      expect(paidSalary).toBeDefined();
      expect(pendingSalary).toBeDefined();
      
      expect(component.getStatusText(paidSalary!.status)).toBe('已支付');
      expect(component.getStatusText(pendingSalary!.status)).toBe('待處理');
    });
  });
});
