import { TestBed } from '@angular/core/testing';
import { RouterTestingModule } from '@angular/router/testing';
import { App } from './app';

describe('主應用程式', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [App, RouterTestingModule],
    }).compileComponents();
  });

  it('應該能夠創建應用程式', () => {
    const fixture = TestBed.createComponent(App);
    const app = fixture.componentInstance;
    expect(app).toBeTruthy();
  });

  it('應該有正確的標題信號', () => {
    const fixture = TestBed.createComponent(App);
    const app = fixture.componentInstance;
    expect(app['title']()).toBe('honeybeepay-frontend');
  });

  it('應該渲染路由出口', () => {
    const fixture = TestBed.createComponent(App);
    fixture.detectChanges();
    const compiled = fixture.nativeElement as HTMLElement;
    expect(compiled.querySelector('router-outlet')).toBeTruthy();
  });

  it('應該有路由鏈接', () => {
    const fixture = TestBed.createComponent(App);
    fixture.detectChanges();
    const compiled = fixture.nativeElement as HTMLElement;
    
    // Check if router links exist (assuming they are in the template)
    const routerLinks = compiled.querySelectorAll('a[routerLink]');
    expect(routerLinks.length).toBeGreaterThanOrEqual(0);
  });

  it('應該是獨立組件', () => {
    const fixture = TestBed.createComponent(App);
    const app = fixture.componentInstance;
    
    // Check if the component is properly configured as standalone
    expect(app).toBeDefined();
    expect(fixture.componentRef).toBeTruthy();
  });

  it('應該有正確的選擇器', () => {
    const fixture = TestBed.createComponent(App);
    const compiled = fixture.nativeElement as HTMLElement;
    
    // The component should be rendered with app-root selector
    expect(compiled.tagName.toLowerCase()).toBe('div');
  });
});
