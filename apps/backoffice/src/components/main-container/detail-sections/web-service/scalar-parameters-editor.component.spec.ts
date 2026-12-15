import { TestBed } from '@angular/core/testing';

import type { DatasetWebServiceScalarParameterForm } from '../../../../models/dataset-detail-form';
import { ScalarParametersEditorComponent } from './scalar-parameters-editor.component';

describe('ScalarParametersEditorComponent', () => {
  it('creates a valid empty scalar parameter at the next position', async () => {
    await TestBed.configureTestingModule({
      imports: [ScalarParametersEditorComponent]
    }).compileComponents();
    const fixture = TestBed.createComponent(ScalarParametersEditorComponent);
    const emissions: DatasetWebServiceScalarParameterForm[][] = [];

    fixture.componentRef.setInput('model', []);
    fixture.componentInstance.modelChange.subscribe((model) => emissions.push(model));
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('.scalar-editor-add button') as HTMLButtonElement).click();

    expect(emissions.at(-1)).toEqual([
      {
        kind: 'STRING',
        position: 0,
        name: '',
        label: '',
        description: '',
        required: false,
        readOnly: false,
        role: '',
        defaultValue: [],
        allowedValues: [],
        pattern: ''
      }
    ]);
  });

  it('rejects duplicate scalar parameter names', async () => {
    await TestBed.configureTestingModule({
      imports: [ScalarParametersEditorComponent]
    }).compileComponents();
    const fixture = TestBed.createComponent(ScalarParametersEditorComponent);
    const parameters: DatasetWebServiceScalarParameterForm[] = [
      {
        kind: 'BOOLEAN', position: 0, name: 'first', label: 'First', description: '',
        required: false, readOnly: false, defaultValue: null
      },
      {
        kind: 'BOOLEAN', position: 1, name: 'second', label: 'Second', description: '',
        required: false, readOnly: false, defaultValue: null
      }
    ];
    fixture.componentRef.setInput('model', parameters);
    fixture.detectChanges();

    const secondNameInput = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('.scalar-item'))[1]
      .querySelector('label input') as HTMLInputElement;
    secondNameInput.value = 'First';
    secondNameInput.dispatchEvent(new Event('input'));
    await fixture.whenStable();

    expect(parameters[1].name).toBe('second');
    expect(secondNameInput.value).toBe('second');
  });

  it('renders default values outside the allowed values box', async () => {
    await TestBed.configureTestingModule({ imports: [ScalarParametersEditorComponent] }).compileComponents();
    const fixture = TestBed.createComponent(ScalarParametersEditorComponent);
    fixture.componentRef.setInput('model', [{
      kind: 'STRING', position: 0, name: 'format', label: 'Format', description: '',
      required: false, readOnly: false, defaultValue: ['json'],
      allowedValues: [{ value: 'json', label: 'JSON' }], pattern: ''
    }]);
    fixture.detectChanges();

    const defaultEditor = fixture.nativeElement.querySelector('app-default-values-editor') as HTMLElement;
    const allowedEditor = fixture.nativeElement.querySelector('app-allowed-values-editor') as HTMLElement;
    expect(defaultEditor).not.toBeNull();
    expect(allowedEditor.contains(defaultEditor)).toBe(false);
  });

  it('moves a scalar parameter to the selected position and reindexes the list', async () => {
    await TestBed.configureTestingModule({
      imports: [ScalarParametersEditorComponent]
    }).compileComponents();
    const fixture = TestBed.createComponent(ScalarParametersEditorComponent);
    const parameters: DatasetWebServiceScalarParameterForm[] = [
      {
        kind: 'BOOLEAN', position: 0, name: 'first', label: 'First', description: '',
        required: false, readOnly: false, defaultValue: null
      },
      {
        kind: 'BOOLEAN', position: 1, name: 'second', label: 'Second', description: '',
        required: false, readOnly: false, defaultValue: null
      }
    ];
    let reordered: DatasetWebServiceScalarParameterForm[] = [];
    fixture.componentRef.setInput('model', parameters);
    fixture.componentInstance.modelChange.subscribe((model) => reordered = model);
    fixture.detectChanges();

    const secondItem = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('.scalar-item'))[1];
    const positionField = Array.from<HTMLElement>(secondItem.querySelectorAll('label'))
      .find((label) => label.textContent?.trim().startsWith('Position'));
    const positionInput = positionField?.querySelector('input') as HTMLInputElement;
    positionInput.value = '1';
    positionInput.dispatchEvent(new Event('input'));
    await fixture.whenStable();

    expect(reordered.map((parameter) => parameter.name)).toEqual(['second', 'first']);
    expect(reordered.map((parameter) => parameter.position)).toEqual([0, 1]);
  });
});
