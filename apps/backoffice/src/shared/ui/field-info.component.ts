import { Component, ElementRef, HostListener, Input, inject } from '@angular/core';

import { AppIconComponent } from './app-icon.component';

const FIELD_INFO = {
  title: 'Human-readable name. Required fields cannot be blank.',
  description: 'Plain-language summary of the resource. Required fields cannot be blank.',
  keywords: 'Terms used to improve discovery. Add one concise term at a time.',
  periodicity: 'How often the dataset is updated or new data becomes available.',
  qualityUrl: 'Optional HTTP(S) URL describing data quality or an external quality assessment.',
  accessRight: 'Classification that describes who may access or use the dataset.',
  conformsTo: 'Standard, specification or model that this resource follows.',
  provenance: 'Origin, processing history and other information about how the resource was produced.',
  datasetType: 'Classification that best describes the dataset content or purpose.',
  version: 'Version identifier supplied by the resource owner.',
  spatialResolution: 'Smallest spatial detail represented, in metres. Must be zero or greater.',
  temporalResolution: 'Smallest time interval represented, in seconds. Must be zero or greater.',
  created: 'Date and time when the resource was originally created.',
  updated: 'Date and time when the resource was last updated.',
  webpage: 'Optional public HTTP(S) page with more information about the software.',
  license: 'License or usage terms that apply to this resource or distribution.',
  downloadUrl: 'Direct HTTP(S) URL from which the software or file can be downloaded.',
  operatingSystem: 'Operating systems on which the software can run.',
  requirements: 'Dependencies, hardware or other prerequisites needed to use the software.',
  repositoryUrl: 'HTTP(S) URL of the source-code repository.',
  programmingLanguages: 'Programming languages used by the source code.',
  softwareRequirements: 'Software packages or services required to build or run the code.',
  runtimePlatform: 'Runtime, framework or execution platform required by the software.',
  identifierType: 'Identifier scheme, for example DOI. Type and value must be completed together.',
  identifierValue: 'Identifier assigned by the selected scheme. Type and value must be completed together.',
  coverageType: 'Choose whether the temporal extent uses calendar dates or geological ages.',
  startTime: 'Beginning of the temporal extent.',
  endTime: 'End of the temporal extent.',
  startAge: 'Beginning of the geological extent in millions of years ago. Must be zero or greater.',
  endAge: 'End of the geological extent in millions of years ago. Must be zero or greater.',
  wkt: 'Geometry in WKT using EPSG:4326. Longitude must be -180 to 180 and latitude -90 to 90.',
  search: 'Filters the available items shown in this editor. It is not saved as metadata.',
  distributionType: 'Choose whether to add a downloadable file or a web-service distribution.',
  byteSize: 'Approximate file size in bytes.',
  format: 'Media type or format exposed by this distribution or service.',
  inputFormat: 'Format accepted as input for this conversion.',
  outputFormat: 'MIME type produced by this conversion.',
  visualizations: 'Views that can use the converted result.',
  message: 'Additional context for the conversion request.',
  serviceType: 'Protocol or service configuration used to access this distribution.',
  dynamicService: 'Marks an HTTP service whose request is driven by longitude and latitude parameters.',
  visibleOn: 'Backoffice views in which this service can be offered.',
  templateUrl: 'HTTP(S) request URL. Parameter placeholders may be included in the path or query.',
  method: 'HTTP method used when invoking the service.',
  documentationUrl: 'Optional HTTP(S) URL containing service documentation.',
  contentType: 'Media type sent in the HTTP request body.',
  bodyTemplate: 'Template used to construct the HTTP request body.',
  bodyRequired: 'Whether clients must send a request body.',
  capabilitiesUrl: 'HTTP(S) endpoint exposing the service capabilities document.',
  defaultLayer: 'Layer selected when the client does not provide one.',
  layerName: 'Protocol layer identifier. Required for each configured layer.',
  defaultStyle: 'Style selected when no explicit layer style is requested.',
  styles: 'Supported style identifiers, separated by commas.',
  transparencyEditable: 'Allows clients to change transparency for this service.',
  defaultTransparency: 'Default transparency setting used by clients.',
  featureTypes: 'Supported WFS feature type names, separated by commas.',
  defaultFeatureType: 'Feature type selected when none is specified.',
  outputFormats: 'Supported response formats, separated by commas.',
  defaultOutputFormat: 'Response format selected when none is specified.',
  resultLimit: 'Maximum number of results returned. Must be at least one.',
  resultLimitEditable: 'Allows clients to change the configured result limit.',
  parameterType: 'Data type used to validate and serialize the parameter.',
  parameterName: 'Unique parameter name used by the request or template.',
  semanticRole: 'Optional well-known meaning used by clients to interpret this parameter.',
  label: 'Human-readable label displayed to users.',
  location: 'Part of the HTTP request where this parameter is sent.',
  position: 'Display and serialization order. Starts at one.',
  required: 'Whether a value must be supplied.',
  readOnly: 'Prevents users from changing the configured value.',
  multiple: 'Allows more than one value for this parameter.',
  explode: 'Serializes multiple query values as separate key-value pairs.',
  pattern: 'Regular expression used to validate text values.',
  minimum: 'Smallest accepted value.',
  maximum: 'Largest accepted value.',
  defaultValue: 'Value used when the caller does not provide one.',
  allowedValues: 'Restricts input to the configured list of values.',
  layout: 'Optional display or serialization hint for date-time values.',
  parameterTemplate: 'Template text expanded using the nested scalar parameters.',
  bulkOptions: 'Add several allowed values separated by commas or new lines.',
  optionValue: 'Accepted value. Values must be unique within the parameter.',
  optionLabel: 'Optional human-readable label for this accepted value.'
} as const;

export type FieldInfoKey = keyof typeof FIELD_INFO;

let nextTooltipId = 0;

@Component({
  selector: 'app-field-info',
  imports: [AppIconComponent],
  templateUrl: './field-info.component.html',
  styleUrl: './field-info.component.css'
})
export class FieldInfoComponent {
  private readonly elementRef = inject(ElementRef<HTMLElement>);

  @Input({ required: true }) field!: FieldInfoKey;
  @Input() placement: 'top' | 'bottom' = 'top';

  protected readonly tooltipId = `field-info-${nextTooltipId++}`;
  protected pinned = false;

  protected get text(): string {
    return FIELD_INFO[this.field];
  }

  protected toggle(event: Event): void {
    event.preventDefault();
    event.stopPropagation();
    this.pinned = !this.pinned;
  }

  @HostListener('document:click', ['$event'])
  protected closeFromOutside(event: Event): void {
    if (!this.elementRef.nativeElement.contains(event.target as Node)) this.pinned = false;
  }

  @HostListener('keydown.escape', ['$event'])
  protected closeFromEscape(event: Event): void {
    event.stopPropagation();
    this.pinned = false;
  }
}
