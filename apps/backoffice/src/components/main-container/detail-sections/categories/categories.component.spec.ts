import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { vi } from 'vitest';

import type { Category, ResourceVersionReference } from '../../../../../generated/backofficeSchemas';
import { ApiService } from '../../../../services/api.service';
import { CategoriesComponent } from './categories.component';

describe('CategoriesComponent', () => {
  it('applies the neutral appearance used by comparison mode', () => {
    TestBed.configureTestingModule({
      imports: [CategoriesComponent],
      providers: [{ provide: ApiService, useValue: { getGroupCategories: vi.fn(() => of([])) } }]
    });
    const fixture = TestBed.createComponent(CategoriesComponent);
    fixture.componentRef.setInput('model', [{ id: 'category-id', name: 'Category' }]);
    fixture.componentRef.setInput('neutralAppearance', true);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('.detail-section-card--neutral')).not.toBeNull();
    expect(fixture.nativeElement.querySelector('.identifier-item')?.textContent).toContain('Category');
  });

  it('shows only selected categories when disabled', () => {
    TestBed.configureTestingModule({
      imports: [CategoriesComponent],
      providers: [{ provide: ApiService, useValue: { getGroupCategories: vi.fn(() => of([])) } }]
    });
    const fixture = TestBed.createComponent(CategoriesComponent);
    fixture.componentRef.setInput('groupId', 'group-id');
    fixture.componentRef.setInput('model', [{ id: 'category-id', name: 'Selected Category' }]);
    fixture.componentRef.setInput('disabled', true);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('.category-row--selected')?.textContent).toContain('Selected Category');
    expect(fixture.nativeElement.querySelector('.category-badge--available')).toBeNull();
    expect(fixture.nativeElement.querySelector('.category-remove')).toBeNull();
    expect(fixture.nativeElement.querySelector('.subtitle')).toBeNull();
  });

  it('shows available categories in their hierarchy without changing selection or search', async () => {
    const categories = [
      category('historical', 'Historical', 'seismology'),
      category('volcanology', 'Volcanology', 'science'),
      category('science', 'Science'),
      category('orphan', 'Orphan', 'missing-parent'),
      category('seismology', 'Seismology', 'science')
    ];
    TestBed.configureTestingModule({
      imports: [CategoriesComponent],
      providers: [{ provide: ApiService, useValue: { getGroupCategories: vi.fn(() => of(categories)) } }]
    });
    const fixture = TestBed.createComponent(CategoriesComponent);
    const emissions: ResourceVersionReference[][] = [];
    fixture.componentInstance.modelChange.subscribe((model) => emissions.push(model));
    fixture.componentRef.setInput('groupId', 'group-id');
    fixture.detectChanges();

    const rows = fixture.nativeElement.querySelectorAll('[data-category-id]') as NodeListOf<HTMLElement>;
    expect(Array.from(rows).map((row) => row.dataset['categoryId'])).toEqual([
      'orphan',
      'science',
      'seismology',
      'historical',
      'volcanology'
    ]);
    expect(Array.from(rows).map((row) => row.dataset['categoryDepth'])).toEqual(['0', '0', '1', '2', '1']);
    expect(rows[3].querySelector('.tree-connector')).not.toBeNull();
    expect(rows[3].textContent).toContain('Child of Seismology');

    (rows[3].querySelector('.category-action') as HTMLButtonElement).click();
    expect(emissions).toEqual([[{ id: 'historical', name: 'Historical' }]]);

    const search = fixture.nativeElement.querySelector('input[type="text"]') as HTMLInputElement;
    search.value = 'historical';
    search.dispatchEvent(new Event('input'));
    await fixture.whenStable();
    fixture.detectChanges();

    const filteredRows = fixture.nativeElement.querySelectorAll('[data-category-id]') as NodeListOf<HTMLElement>;
    expect(filteredRows).toHaveLength(1);
    expect(filteredRows[0].dataset['categoryDepth']).toBe('2');
    expect(filteredRows[0].textContent).toContain('Child of Seismology');
  });

});

function category(id: string, name: string, parentCategoryId: string | null = null): Category {
  return {
    id,
    group_id: 'group-id',
    parent_category_id: parentCategoryId,
    name
  };
}
