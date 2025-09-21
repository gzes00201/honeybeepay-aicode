import { TestBed } from '@angular/core/testing';
import { HttpClientTestingModule, HttpTestingController } from '@angular/common/http/testing';
import { ApiService } from './api';

describe('API 服務', () => {
  let service: ApiService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [HttpClientTestingModule],
      providers: [ApiService]
    });
    service = TestBed.inject(ApiService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('應該能夠創建服務', () => {
    expect(service).toBeTruthy();
  });

  describe('員工 API', () => {
    it('應該能夠獲取所有員工', () => {
      const mockEmployees = [
        { id: 1, name: 'John Doe', email: 'john@example.com' },
        { id: 2, name: 'Jane Smith', email: 'jane@example.com' }
      ];

      service.getEmployees().subscribe(employees => {
        expect(employees).toEqual(mockEmployees);
      });

      const req = httpMock.expectOne('/api/v1/employees');
      expect(req.request.method).toBe('GET');
      req.flush(mockEmployees);
    });

    it('應該能夠根據 ID 獲取特定員工', () => {
      const mockEmployee = { id: 1, name: 'John Doe', email: 'john@example.com' };

      service.getEmployee(1).subscribe(employee => {
        expect(employee).toEqual(mockEmployee);
      });

      const req = httpMock.expectOne('/api/v1/employees/1');
      expect(req.request.method).toBe('GET');
      req.flush(mockEmployee);
    });

    it('應該能夠創建新員工', () => {
      const newEmployee = { name: 'John Doe', email: 'john@example.com' };
      const createdEmployee = { id: 1, ...newEmployee };

      service.createEmployee(newEmployee).subscribe(employee => {
        expect(employee).toEqual(createdEmployee);
      });

      const req = httpMock.expectOne('/api/v1/employees');
      expect(req.request.method).toBe('POST');
      expect(req.request.body).toEqual(newEmployee);
      req.flush(createdEmployee);
    });

    it('應該能夠更新員工資訊', () => {
      const updatedEmployee = { id: 1, name: 'John Updated', email: 'john@example.com' };

      service.updateEmployee(1, updatedEmployee).subscribe(employee => {
        expect(employee).toEqual(updatedEmployee);
      });

      const req = httpMock.expectOne('/api/v1/employees/1');
      expect(req.request.method).toBe('PUT');
      expect(req.request.body).toEqual(updatedEmployee);
      req.flush(updatedEmployee);
    });

    it('應該能夠刪除員工', () => {
      service.deleteEmployee(1).subscribe(response => {
        expect(response).toBeTruthy();
      });

      const req = httpMock.expectOne('/api/v1/employees/1');
      expect(req.request.method).toBe('DELETE');
      req.flush({});
    });
  });

  describe('薪資 API', () => {
    it('應該能夠獲取所有薪資記錄', () => {
      const mockSalaries = [
        { id: 1, employee_id: 1, amount: 50000, currency: 'TWD' },
        { id: 2, employee_id: 2, amount: 60000, currency: 'TWD' }
      ];

      service.getSalaries().subscribe(salaries => {
        expect(salaries).toEqual(mockSalaries);
      });

      const req = httpMock.expectOne('/api/v1/salaries');
      expect(req.request.method).toBe('GET');
      req.flush(mockSalaries);
    });

    it('應該能夠根據 ID 獲取特定薪資記錄', () => {
      const mockSalary = { id: 1, employee_id: 1, amount: 50000, currency: 'TWD' };

      service.getSalary(1).subscribe(salary => {
        expect(salary).toEqual(mockSalary);
      });

      const req = httpMock.expectOne('/api/v1/salaries/1');
      expect(req.request.method).toBe('GET');
      req.flush(mockSalary);
    });

    it('應該能夠創建新薪資記錄', () => {
      const newSalary = { employee_id: 1, amount: 50000, currency: 'TWD' };
      const createdSalary = { id: 1, ...newSalary };

      service.createSalary(newSalary).subscribe(salary => {
        expect(salary).toEqual(createdSalary);
      });

      const req = httpMock.expectOne('/api/v1/salaries');
      expect(req.request.method).toBe('POST');
      expect(req.request.body).toEqual(newSalary);
      req.flush(createdSalary);
    });

    it('應該能夠更新薪資記錄', () => {
      const updatedSalary = { id: 1, employee_id: 1, amount: 55000, currency: 'TWD' };

      service.updateSalary(1, updatedSalary).subscribe(salary => {
        expect(salary).toEqual(updatedSalary);
      });

      const req = httpMock.expectOne('/api/v1/salaries/1');
      expect(req.request.method).toBe('PUT');
      expect(req.request.body).toEqual(updatedSalary);
      req.flush(updatedSalary);
    });

    it('應該能夠刪除薪資記錄', () => {
      service.deleteSalary(1).subscribe(response => {
        expect(response).toBeTruthy();
      });

      const req = httpMock.expectOne('/api/v1/salaries/1');
      expect(req.request.method).toBe('DELETE');
      req.flush({});
    });
  });

  describe('系統 API', () => {
    it('應該能夠執行健康檢查', () => {
      const mockHealthResponse = { status: 'ok', timestamp: '2024-01-01T00:00:00Z' };

      service.healthCheck().subscribe(response => {
        expect(response).toEqual(mockHealthResponse);
      });

      const req = httpMock.expectOne('/api/v1/health');
      expect(req.request.method).toBe('GET');
      req.flush(mockHealthResponse);
    });
  });
});
