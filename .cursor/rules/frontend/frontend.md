# HoneyBeePay 前端開發規範

## 技術棧
- **框架**: Angular 17+
- **語言**: TypeScript
- **樣式**: SCSS
- **UI 庫**: Angular Material
- **建構工具**: Angular CLI
- **容器化**: Docker

## 專案結構
```
frontend/honeybeepay-frontend/
├── src/
│   ├── app/
│   │   ├── components/       # Angular 組件
│   │   │   ├── dashboard/    # 儀表板組件
│   │   │   ├── employee-list/ # 員工列表組件
│   │   │   └── salary-list/  # 薪資列表組件
│   │   ├── services/         # 服務層
│   │   │   └── api.service.ts # API 服務
│   │   ├── app.component.*   # 主應用程式組件
│   │   ├── app.config.ts     # 應用程式配置
│   │   ├── app.routes.ts     # 路由配置
│   │   └── app.scss          # 全域樣式
│   ├── index.html           # 主 HTML 檔案
│   ├── main.ts              # 應用程式入口
│   └── styles.scss          # 全域樣式
├── angular.json             # Angular 配置
├── package.json             # Node.js 依賴
├── tsconfig.json            # TypeScript 配置
└── Dockerfile               # Docker 配置
```

## 核心組件結構

### DashboardComponent (儀表板)
- 顯示系統統計資訊
- 員工總數、薪資總額等關鍵指標
- 使用 Angular Material 卡片組件

### EmployeeListComponent (員工列表)
- 員工資料的 CRUD 操作
- 表格顯示員工資訊
- 支援搜尋和篩選功能

### SalaryListComponent (薪資列表)
- 薪資記錄的 CRUD 操作
- 表格顯示薪資資訊
- 支援按員工、日期篩選

### ApiService (API 服務)
- 統一處理 HTTP 請求
- 封裝後端 API 調用
- 錯誤處理和回應轉換

## 開發規範

### 1. 組件規範
- 使用 Angular 獨立組件 (standalone components)
- 組件檔案命名使用 kebab-case
- 每個組件包含 `.ts`、`.html`、`.scss`、`.spec.ts` 檔案
- 組件邏輯與樣式分離

### 2. 服務規範
- 所有 HTTP 請求統一通過 `ApiService` 處理
- 服務使用 `@Injectable` 裝飾器
- 適當的錯誤處理和回應轉換
- 使用 RxJS 進行異步操作

### 3. 路由規範
- 使用 Angular Router 進行頁面導航
- 路由配置在 `app.routes.ts`
- 支援路由守衛和懶加載
- 適當的錯誤頁面處理

### 4. 樣式規範
- 使用 SCSS 進行樣式開發
- 遵循 Angular Material 設計系統
- 支援響應式設計 (桌面和行動裝置)
- 使用 CSS 變數進行主題管理

### 5. 國際化規範
- 支援中文介面
- 使用 Angular i18n 進行國際化
- 適當的本地化處理

## 組件開發模板

### 基本組件結構
```typescript
import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatCardModule } from '@angular/material/card';

@Component({
  selector: 'app-component-name',
  standalone: true,
  imports: [CommonModule, MatCardModule],
  templateUrl: './component-name.html',
  styleUrls: ['./component-name.scss']
})
export class ComponentNameComponent {
  // 組件邏輯
}
```

### 服務結構
```typescript
import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

@Injectable({
  providedIn: 'root'
})
export class ApiService {
  private baseUrl = 'http://localhost:8080/api/v1';

  constructor(private http: HttpClient) {}

  // API 方法
  getEmployees(): Observable<any> {
    return this.http.get(`${this.baseUrl}/employees`);
  }
}
```

## 樣式規範

### 1. SCSS 結構
```scss
// 組件樣式
.component-name {
  // 主要樣式
  
  &__element {
    // 元素樣式
  }
  
  &--modifier {
    // 修飾符樣式
  }
}
```

### 2. Angular Material 使用
- 優先使用 Angular Material 組件
- 遵循 Material Design 設計原則
- 適當的主題配置和自定義

### 3. 響應式設計
```scss
// 桌面版
@media (min-width: 768px) {
  .component {
    // 桌面樣式
  }
}

// 行動版
@media (max-width: 767px) {
  .component {
    // 行動樣式
  }
}
```

## 測試規範

### 1. 單元測試
- 每個組件和服務都應該有對應的測試檔案
- 使用 Jasmine 和 Karma 進行測試
- 測試覆蓋率目標 > 80%

### 2. 測試命令
```bash
ng test                    # 執行單元測試
ng test --watch           # 監聽模式測試
ng test --code-coverage   # 生成覆蓋率報告
```

### 3. 測試結構
```typescript
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ComponentNameComponent } from './component-name.component';

describe('ComponentNameComponent', () => {
  let component: ComponentNameComponent;
  let fixture: ComponentFixture<ComponentNameComponent>;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [ComponentNameComponent]
    });
    fixture = TestBed.createComponent(ComponentNameComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
```

## 常用指令

### 開發環境
```bash
# 啟動前端開發服務器
./scripts/dev-frontend.sh

# 或使用 Angular CLI
ng serve
```

### 建構和部署
```bash
ng build                    # 建構專案
ng build --prod            # 生產環境建構
ng build --watch           # 監聽模式建構
```

### 測試命令
```bash
ng test                    # 執行測試
ng test --code-coverage    # 測試覆蓋率
ng e2e                     # 端到端測試
```

### 代碼生成
```bash
ng generate component component-name    # 生成組件
ng generate service service-name        # 生成服務
ng generate module module-name          # 生成模組
```

## 代碼風格

### 1. TypeScript 規範
- 使用嚴格的 TypeScript 配置
- 適當的型別定義和介面
- 遵循 Angular 的命名慣例

### 2. 命名規範
- 組件檔案使用 kebab-case
- 類別名稱使用 PascalCase
- 變數和方法使用 camelCase
- 常數使用 UPPER_SNAKE_CASE

### 3. 格式化
- 使用 Prettier 進行代碼格式化
- 遵循 Angular 的縮排和空格規範
- 適當的註釋和文檔

## 依賴管理

### 主要依賴
- `@angular/core` - Angular 核心
- `@angular/common` - Angular 通用模組
- `@angular/material` - Angular Material
- `@angular/cdk` - Angular CDK
- `rxjs` - 響應式程式設計

### 開發依賴
- `@angular/cli` - Angular CLI
- `@angular-devkit/build-angular` - 建構工具
- `typescript` - TypeScript 編譯器
- `karma` - 測試運行器
- `jasmine` - 測試框架

## 注意事項

1. 前端組件使用 Angular Material 保持一致性
2. 支援桌面和行動裝置的響應式設計
3. 適當的錯誤處理和用戶提示
4. 使用 Angular 的依賴注入系統
5. 遵循 Angular 的生命週期鉤子
6. 適當的記憶體管理和訂閱清理

## 最佳實踐

### 1. 性能優化
- 使用 OnPush 變更檢測策略
- 適當的懶加載和代碼分割
- 避免不必要的 DOM 操作

### 2. 安全性
- 適當的輸入驗證和清理
- 使用 Angular 的安全功能
- 避免 XSS 攻擊

### 3. 可維護性
- 清晰的組件結構和職責分離
- 適當的抽象和重構
- 良好的文檔和註釋
