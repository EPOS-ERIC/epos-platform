import { TestBed } from '@angular/core/testing';

import { LayerStylesEditorComponent } from './layer-styles-editor.component';

describe('LayerStylesEditorComponent', () => {
  it('selects a default style and keeps it aligned when renamed', async () => {
    await TestBed.configureTestingModule({ imports: [LayerStylesEditorComponent] }).compileComponents();
    const fixture = TestBed.createComponent(LayerStylesEditorComponent);
    const layer = { name: 'roads', defaultStyle: 'line', styles: ['line', 'fill'] };
    fixture.componentRef.setInput('model', layer);
    fixture.detectChanges();

    const defaultControls = fixture.nativeElement.querySelectorAll(
      '.layer-style-default input'
    ) as NodeListOf<HTMLInputElement>;
    expect(Array.from(defaultControls, (control) => control.checked)).toEqual([true, false]);

    defaultControls[1].checked = true;
    defaultControls[1].dispatchEvent(new Event('change'));
    fixture.detectChanges();
    expect(layer.defaultStyle).toBe('fill');

    const secondStyleInput = fixture.nativeElement.querySelectorAll(
      '.layer-style-input input'
    )[1] as HTMLInputElement;
    secondStyleInput.value = 'polygon';
    secondStyleInput.dispatchEvent(new Event('input'));
    await fixture.whenStable();
    expect(layer.defaultStyle).toBe('polygon');
  });

  it('clears the default style when its row is removed', async () => {
    await TestBed.configureTestingModule({ imports: [LayerStylesEditorComponent] }).compileComponents();
    const fixture = TestBed.createComponent(LayerStylesEditorComponent);
    const layer = { name: 'roads', defaultStyle: 'line', styles: ['line'] };
    fixture.componentRef.setInput('model', layer);
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('.layer-style-remove') as HTMLButtonElement).click();

    expect(layer.styles).toEqual([]);
    expect(layer.defaultStyle).toBe('');
  });
});
