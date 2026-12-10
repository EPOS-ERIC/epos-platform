import { TestBed } from '@angular/core/testing';
import { vi } from 'vitest';

import { KeywordChipsComponent } from './keyword-chips.component';

describe('KeywordChipsComponent', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({ imports: [KeywordChipsComponent] });
  });

  it('adds trimmed, unique keywords with Enter', () => {
    const fixture = TestBed.createComponent(KeywordChipsComponent);
    fixture.componentRef.setInput('keywords', ['Earth']);
    const emitted = vi.fn();
    fixture.componentInstance.keywordsChange.subscribe(emitted);
    fixture.detectChanges();

    const input = fixture.nativeElement.querySelector('.keyword-input') as HTMLInputElement;
    input.value = ' earth, Science ';
    input.dispatchEvent(new Event('input'));
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));

    expect(emitted).toHaveBeenCalledWith(['Earth', 'Science']);
  });

  it('preserves commas within a value', () => {
    const fixture = TestBed.createComponent(KeywordChipsComponent);
    fixture.componentRef.setInput('splitOnComma', false);
    const emitted = vi.fn();
    fixture.componentInstance.keywordsChange.subscribe(emitted);
    fixture.detectChanges();

    const input = fixture.nativeElement.querySelector('.keyword-input') as HTMLInputElement;
    input.value = 'https://example.test/source?ids=1,2';
    input.dispatchEvent(new Event('input'));
    input.dispatchEvent(new KeyboardEvent('keydown', { key: ',' }));

    expect(emitted).not.toHaveBeenCalled();

    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));

    expect(emitted).toHaveBeenCalledWith(['https://example.test/source?ids=1,2']);
  });

  it('removes a keyword by index', () => {
    const fixture = TestBed.createComponent(KeywordChipsComponent);
    fixture.componentRef.setInput('keywords', ['Earth', 'Science']);
    const emitted = vi.fn();
    fixture.componentInstance.keywordsChange.subscribe(emitted);
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('.keyword-chip button') as HTMLButtonElement).click();

    expect(emitted).toHaveBeenCalledWith(['Science']);
  });

  it('renders read-only chips without editing controls when disabled', () => {
    const fixture = TestBed.createComponent(KeywordChipsComponent);
    fixture.componentRef.setInput('keywords', ['Earth']);
    fixture.componentRef.setInput('disabled', true);
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Earth');
    expect(fixture.nativeElement.querySelector('input')).toBeNull();
    expect(fixture.nativeElement.querySelector('button')).toBeNull();
  });

  it('uses custom labels when editing non-keyword values', () => {
    const fixture = TestBed.createComponent(KeywordChipsComponent);
    fixture.componentRef.setInput('keywords', ['https://example.test/source']);
    fixture.componentRef.setInput('itemLabel', 'data source');
    fixture.componentRef.setInput('placeholder', 'Add data source URL');
    fixture.detectChanges();

    expect((fixture.nativeElement.querySelector('input') as HTMLInputElement).placeholder)
      .toBe('Add data source URL');
    expect(fixture.nativeElement.querySelector('button')?.getAttribute('aria-label'))
      .toBe('Remove data source https://example.test/source');
  });
});
