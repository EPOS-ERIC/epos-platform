import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { vi } from 'vitest';

import type { Group } from '../../../generated/backofficeSchemas';
import { GroupsStore } from '../../stores/groups.store';
import { CapabilitiesService } from '../../services/capabilities.service';
import { NavigationSidebarComponent } from './navigation-sidebar.component';

describe('NavigationSidebarComponent', () => {
  const logoLightUrl = signal('OSS_Logos/logo-opensource-1-dark.png');

  beforeEach(() => {
    logoLightUrl.set('OSS_Logos/logo-opensource-1-dark.png');
    TestBed.configureTestingModule({
      providers: [
        { provide: GroupsStore, useValue: { conceptName: (_group: Group) => 'DATA' } },
        { provide: CapabilitiesService, useValue: { logoLightUrl } }
      ]
    });
  });

  it('uses remote branding and falls back to text when the logo fails', async () => {
    logoLightUrl.set('https://branding.example.org/logo-light.svg');
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.detectChanges();

    const logo = fixture.nativeElement.querySelector('.brand-mark img') as HTMLImageElement;
    expect(logo.getAttribute('src')).toBe('https://branding.example.org/logo-light.svg');
    logo.dispatchEvent(new Event('error'));
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('.brand-mark img')).toBeNull();
    expect(fixture.nativeElement.querySelector('.brand-mark')?.textContent).toContain('Backoffice');
  });

  it('links to the current user memberships page', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('selectedGroupId', 'group-id');
    fixture.detectChanges();

    const link = fixture.nativeElement.querySelector('.membership-request-button') as HTMLAnchorElement;
    expect(link.textContent).toContain('My memberships');
    expect(link.getAttribute('href')).toBe('/memberships?groupId=group-id&returnUrl=%2Fdata');
  });

  it('uses the supplied label for comparison navigation', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('detailSectionLabel', 'Compare');
    fixture.componentRef.setInput('detailRootLabel', 'Dataset');
    fixture.componentRef.setInput('detailItems', [
      { label: 'General Information', anchor: 'compare-general-information' },
      { label: 'Distributions', anchor: 'compare-distributions' }
    ]);
    fixture.detectChanges();

    expect((fixture.nativeElement.querySelector('.nav-section-title') as HTMLElement).textContent?.trim()).toBe('Compare');
    const root = fixture.nativeElement.querySelector('.nav-tree-item--root') as HTMLElement;
    const rootChildren = root.querySelector('.nav-tree-children--root') as HTMLElement;
    expect(root.querySelector('.nav-root-label')?.textContent?.trim()).toBe('Dataset');
    expect(root.querySelector('.nav-item--tree-link')?.getAttribute('href')).toBe('#compare-general-information');
    expect(rootChildren.classList.contains('nav-tree-children--bounded')).toBe(true);
    expect(root.querySelector('[href="#compare-distributions"]')).toBeNull();
    const distributions = fixture.nativeElement.querySelector('[href="#compare-distributions"]') as HTMLAnchorElement;
    expect(distributions.closest('.nav-tree-item')?.parentElement).toBe(fixture.nativeElement.querySelector('.nav-section--detail'));

    const rootToggle = root.querySelector('.detail-root-toggle-button') as HTMLButtonElement;
    expect(rootToggle.getAttribute('aria-expanded')).toBe('true');
    rootToggle.click();
    fixture.detectChanges();

    expect(rootToggle.getAttribute('aria-expanded')).toBe('false');
    expect(root.querySelector('.nav-item--tree-link')).toBeNull();
  });

  it('renders distributions alongside the resource root', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('detailRootLabel', 'Dataset');
    fixture.componentRef.setInput('detailItems', [
      { label: 'General Information', anchor: 'general-information' },
      { label: 'Distributions', anchor: 'distributions' }
    ]);
    fixture.detectChanges();

    const detailSection = fixture.nativeElement.querySelector('.nav-section--detail') as HTMLElement;
    const root = detailSection.querySelector('.nav-tree-item--root') as HTMLElement;
    const distributions = detailSection.querySelector('[href="#distributions"]') as HTMLAnchorElement;
    expect(root.querySelector('[href="#general-information"]')).not.toBeNull();
    expect(root.querySelector('[href="#distributions"]')).toBeNull();
    expect(distributions.closest('.nav-tree-item')?.parentElement).toBe(detailSection);
  });

  it('preserves the current detail route and query parameters when selecting a section', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('detailRootLabel', 'Dataset');
    fixture.componentRef.setInput('detailItems', [
      { label: 'General Information', anchor: 'general-information' }
    ]);
    fixture.detectChanges();
    const previousUrl = `${window.location.pathname}${window.location.search}${window.location.hash}`;
    window.history.replaceState({}, '', '/data/resource-id/version-id?groupId=group-id&dataType=dataset');

    (fixture.nativeElement.querySelector('[href="#general-information"]') as HTMLAnchorElement).click();

    expect(window.location.pathname).toBe('/data/resource-id/version-id');
    expect(window.location.search).toBe('?groupId=group-id&dataType=dataset');
    expect(window.location.hash).toBe('#general-information');
    window.history.replaceState({}, '', previousUrl);
  });

  it('keeps the active detail item in sync with manual scrolling', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const general = document.createElement('section');
    general.id = 'general-information';
    general.getBoundingClientRect = () => ({ top: -200 }) as DOMRect;
    const spatial = document.createElement('section');
    spatial.id = 'spatial-coverage';
    spatial.getBoundingClientRect = () => ({ top: 20 }) as DOMRect;
    document.body.append(general, spatial);

    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('detailRootLabel', 'Dataset');
    fixture.componentRef.setInput('detailItems', [
      { label: 'General Information', anchor: 'general-information' },
      { label: 'Spatial Coverage', anchor: 'spatial-coverage' }
    ]);
    fixture.detectChanges();
    (fixture.componentInstance as unknown as { syncActiveDetailAnchor(): void }).syncActiveDetailAnchor();
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('.nav-item--tree-link.active')?.getAttribute('href')).toBe('#spatial-coverage');
    general.remove();
    spatial.remove();
  });

  it('shows a single global management entry when an admin capability is granted', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('canAccessGlobalManage', true);
    fixture.componentRef.setInput('globalManageReturnUrl', '/software?groupId=group-id');
    fixture.detectChanges();

    const adminLinks = fixture.nativeElement.querySelectorAll('.admin-nav-section .nav-item') as NodeListOf<HTMLAnchorElement>;
    expect(adminLinks).toHaveLength(1);
    expect(adminLinks[0].textContent).toContain('Manage');
    expect(adminLinks[0].getAttribute('href')).toBe('/global-manage?returnUrl=%2Fsoftware%3FgroupId%3Dgroup-id');
  });

  it('uses an accordion for the main navigation groups', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('currentSectionPath', 'data');
    fixture.detectChanges();
    const navigateByUrl = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);

    const toggles = fixture.nativeElement.querySelectorAll('.main-tree-toggle-button') as NodeListOf<HTMLButtonElement>;
    const mainLinks = fixture.nativeElement.querySelectorAll('.nav-item--main') as NodeListOf<HTMLAnchorElement>;
    expect(mainLinks).toHaveLength(4);
    expect(toggles).toHaveLength(3);
    expect(toggles[0].getAttribute('aria-expanded')).toBe('true');
    expect(toggles[1].getAttribute('aria-expanded')).toBe('false');

    toggles[1].click();
    fixture.detectChanges();

    expect(toggles[0].getAttribute('aria-expanded')).toBe('false');
    expect(toggles[1].getAttribute('aria-expanded')).toBe('true');
    expect(navigateByUrl).toHaveBeenCalledOnce();
    expect(navigateByUrl).toHaveBeenCalledWith('/software');

    toggles[1].click();
    fixture.detectChanges();

    expect(toggles[1].getAttribute('aria-expanded')).toBe('false');
    expect(navigateByUrl).toHaveBeenCalledOnce();

    toggles[0].click();
    fixture.detectChanges();

    expect(toggles[0].getAttribute('aria-expanded')).toBe('true');
    expect(navigateByUrl).toHaveBeenCalledOnce();
  });

  it('renders ALL as a main link without a group accordion', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('currentSectionPath', 'all');
    fixture.detectChanges();

    const mainLinks = Array.from(fixture.nativeElement.querySelectorAll('.nav-item--main')) as HTMLAnchorElement[];
    const allLink = mainLinks.find((link) => link.getAttribute('href') === '/all')!;
    const allTreeItem = allLink.closest('.nav-tree-item') as HTMLElement;
    expect(mainLinks.at(-1)).toBe(allLink);
    expect(allLink.textContent?.trim()).toBe('ALL');
    expect(allLink.getAttribute('href')).toBe('/all');
    expect(allLink.classList.contains('active')).toBe(true);
    expect(allTreeItem.querySelector('.main-tree-toggle-button')).toBeNull();
    expect(allTreeItem.querySelector('.main-tree-panel')).toBeNull();
  });

  it('marks the URL-selected group as active', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('groups', [
      { id: 'group-1', name: 'First Group', position: 1, concept_id: 'data-concept' },
      { id: 'b7bcbcdf-cfaa-555a-afbb-3892c08ed2d2', name: 'Geochemistry', logo: 'https://example.org/geochemistry.png', position: 2, concept_id: 'data-concept' }
    ]);
    fixture.componentRef.setInput('currentSectionPath', 'data');
    fixture.componentRef.setInput('selectedGroupId', 'b7bcbcdf-cfaa-555a-afbb-3892c08ed2d2');
    fixture.detectChanges();

    const selected = fixture.nativeElement.querySelector('.nav-item--sub.active') as HTMLAnchorElement;
    expect(selected.textContent).toContain('Geochemistry');
    expect(selected.getAttribute('href')).toBe('/data?groupId=b7bcbcdf-cfaa-555a-afbb-3892c08ed2d2');
    expect((selected.querySelector('.group-nav-icon') as HTMLImageElement).getAttribute('src'))
      .toBe('https://example.org/geochemistry.png');
  });

  it('exposes the disabled action reason as a hover tooltip', async () => {
    await TestBed.configureTestingModule({
      imports: [NavigationSidebarComponent],
      providers: [provideRouter([])]
    }).compileComponents();
    const fixture = TestBed.createComponent(NavigationSidebarComponent);
    fixture.componentRef.setInput('detailItems', [{ label: 'General Information', anchor: 'general-information' }]);
    fixture.componentRef.setInput('detailActions', [{
      key: 'submit',
      label: 'Submit',
      disabled: true,
      disabledReason: 'Submit will be available after the next successful save.'
    }]);
    fixture.detectChanges();

    const wrapper = fixture.nativeElement.querySelector('.sidebar-action-wrapper') as HTMLElement;
    expect(wrapper.getAttribute('title')).toBe('Submit will be available after the next successful save.');
    expect((wrapper.querySelector('button') as HTMLButtonElement).disabled).toBe(true);
  });
});
