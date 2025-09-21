# HoneyBeePay 前端測試指南

## 概述

本專案使用 Angular 的內建測試框架（Jasmine + Karma）進行單元測試和組件測試。

## 測試結構

```
src/
├── app/
│   ├── components/
│   │   ├── dashboard/
│   │   │   └── dashboard.spec.ts          # Dashboard 組件測試
│   │   ├── employee-list/
│   │   │   └── employee-list.spec.ts      # 員工列表組件測試
│   │   └── salary-list/
│   │       └── salary-list.spec.ts        # 薪資列表組件測試
│   ├── services/
│   │   └── api.spec.ts                   # API 服務測試
│   └── app.spec.ts                       # 主應用程式測試
├── test-utils/
│   ├── test-helpers.ts                   # 測試輔助工具
│   └── test-setup.ts                    # 測試環境設置
└── test.ts                              # 測試入口點
```

## 運行測試

### 基本測試命令

```bash
# 運行所有測試（監聽模式）
npm test

# 運行測試（CI 模式，無監聽）
npm run test:ci

# 運行測試並生成覆蓋率報告
npm run test:coverage

# 調試模式（使用 Chrome 瀏覽器）
npm run test:debug
```

### 測試配置

- **測試框架**: Jasmine 5.x
- **測試運行器**: Karma 6.x
- **瀏覽器**: Chrome (開發) / ChromeHeadless (CI)
- **覆蓋率工具**: karma-coverage

## 測試覆蓋率目標

- **語句覆蓋率**: 80%
- **分支覆蓋率**: 80%
- **函數覆蓋率**: 80%
- **行覆蓋率**: 80%

## 測試類型

### 1. 單元測試 (Unit Tests)

測試個別函數、方法或類別的行為：

```typescript
describe('ApiService', () => {
  it('should get all employees', () => {
    // 測試 API 服務的 getEmployees 方法
  });
});
```

### 2. 組件測試 (Component Tests)

測試 Angular 組件的行為和渲染：

```typescript
describe('DashboardComponent', () => {
  it('should load dashboard data successfully', async () => {
    // 測試組件初始化時載入數據
  });
});
```

### 3. 服務測試 (Service Tests)

測試 Angular 服務的 HTTP 請求和業務邏輯：

```typescript
describe('ApiService', () => {
  it('should handle API errors gracefully', () => {
    // 測試錯誤處理
  });
});
```

## 測試最佳實踐

### 1. 測試命名規範

- 使用描述性的測試名稱
- 遵循 "should [expected behavior] when [condition]" 格式
- 使用中文描述業務邏輯

```typescript
it('should load employees successfully when API returns data', () => {
  // 測試邏輯
});
```

### 2. 測試結構

使用 `describe` 和 `it` 組織測試：

```typescript
describe('ComponentName', () => {
  describe('methodName', () => {
    it('should do something when condition is met', () => {
      // 測試邏輯
    });
  });
});
```

### 3. Mock 和 Spy

使用 Jasmine 的 spy 功能模擬依賴：

```typescript
const apiServiceSpy = jasmine.createSpyObj('ApiService', ['getEmployees']);
apiServiceSpy.getEmployees.and.returnValue(of(mockData));
```

### 4. 異步測試

使用 `async/await` 或 `fixture.whenStable()` 處理異步操作：

```typescript
it('should handle async operations', async () => {
  component.someAsyncMethod();
  await fixture.whenStable();
  expect(component.result).toBe(expectedValue);
});
```

## 測試工具

### TestHelpers 類別

提供常用的測試輔助方法：

```typescript
import { TestHelpers } from '../test-utils/test-helpers';

// 獲取元素
const element = TestHelpers.getElement(fixture, '.my-class');

// 點擊元素
TestHelpers.clickElement(fixture, 'button');

// 設置輸入值
TestHelpers.setInputValue(fixture, 'input', 'test value');
```

### MockDataFactory 類別

提供 Mock 數據生成：

```typescript
import { MockDataFactory } from '../test-utils/test-helpers';

// 創建員工 Mock 數據
const employee = MockDataFactory.createEmployee({ name: 'John Doe' });

// 創建員工列表
const employees = MockDataFactory.createEmployeeList(5);
```

## 常見測試模式

### 1. HTTP 服務測試

```typescript
it('should make HTTP request', () => {
  service.getData().subscribe(data => {
    expect(data).toEqual(expectedData);
  });

  const req = httpMock.expectOne('/api/data');
  expect(req.request.method).toBe('GET');
  req.flush(expectedData);
});
```

### 2. 組件初始化測試

```typescript
it('should initialize component', () => {
  expect(component).toBeTruthy();
  expect(component.property).toBe(expectedValue);
});
```

### 3. 錯誤處理測試

```typescript
it('should handle errors gracefully', () => {
  apiService.getData.and.returnValue(throwError('Error'));
  
  component.loadData();
  
  expect(component.hasError).toBe(true);
  expect(component.errorMessage).toBe('Error');
});
```

## 調試測試

### 1. 使用 console.log

```typescript
it('should debug test', () => {
  console.log('Component state:', component);
  console.log('Fixture element:', fixture.debugElement.nativeElement);
});
```

### 2. 使用瀏覽器調試

運行 `npm run test:debug` 在 Chrome 中調試測試。

### 3. 檢查覆蓋率報告

運行 `npm run test:coverage` 後，查看 `coverage/` 目錄中的 HTML 報告。

## 持續集成

在 CI/CD 管道中使用：

```bash
# 安裝依賴
npm install

# 運行測試
npm run test:ci

# 檢查覆蓋率
npm run test:coverage
```

## 故障排除

### 常見問題

1. **測試超時**: 增加 `jasmine.DEFAULT_TIMEOUT_INTERVAL`
2. **異步測試失敗**: 確保使用 `await fixture.whenStable()`
3. **Mock 不工作**: 檢查 spy 的設置和返回值
4. **元素找不到**: 確保在 `fixture.detectChanges()` 後查找元素

### 調試技巧

1. 使用 `fixture.debugElement.nativeElement` 檢查 DOM
2. 使用 `console.log` 輸出組件狀態
3. 檢查測試環境設置是否正確
4. 確保所有依賴都已正確 Mock

## 參考資源

- [Angular Testing Guide](https://angular.io/guide/testing)
- [Jasmine Documentation](https://jasmine.github.io/)
- [Karma Documentation](https://karma-runner.github.io/)
- [Angular Material Testing](https://material.angular.io/guide/testing)