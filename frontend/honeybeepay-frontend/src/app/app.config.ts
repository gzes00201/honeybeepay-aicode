import { ApplicationConfig, importProvidersFrom } from '@angular/core';
import { provideRouter } from '@angular/router';
import { provideAnimations } from '@angular/platform-browser/animations';
import { provideAnimationsAsync } from '@angular/platform-browser/animations/async';
import { HttpClientModule } from '@angular/common/http';

import { routes } from './app.routes';

// 應用程式配置
// 設定 Angular 應用程式的全域提供者和配置
export const appConfig: ApplicationConfig = {
  providers: [
    provideRouter(routes),           // 提供路由功能
    provideAnimationsAsync(),        // 提供動畫支援 (異步)
    importProvidersFrom(HttpClientModule) // 提供 HTTP 客戶端功能
  ]
};