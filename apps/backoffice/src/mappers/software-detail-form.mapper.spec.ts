import type {
  SoftwareApplicationResourceMetadata,
  SoftwareSourceCodeResourceMetadata
} from '../../generated/backofficeSchemas';
import { describe, expect, it } from 'vitest';
import {
  isSoftwareDescriptionValid,
  softwareApplicationUrlValidationIssues,
  softwareRequiredFieldValidationIssues,
  softwareSourceCodeUrlValidationIssues,
  toSoftwareApplicationSaveRequest,
  toSoftwareSourceCodeSaveRequest
} from './software-detail-form.mapper';

function applicationForm(): SoftwareApplicationResourceMetadata {
  return {
    resource_type: 'software-application',
    name: 'Application name',
    description: 'Application description',
    keywords: ['catalogue'],
    license: '   ',
    version: '1.0',
    download_url: null,
    requirements: '',
    operating_system: 'Linux',
    main_entity_of_page: ' ',
    creators: [
      { id: 'creator-id', name: 'Creator' },
      { id: '', name: 'Ignored' }
    ],
    identifiers: [
      { id: 'identifier-id', resource_id: 'identifier-resource-id', type: 'DOI', value: '10.123/example' },
      { id: 'ignored-id', resource_id: 'ignored-resource-id', type: ' ', value: 'ignored' }
    ],
    contact_points: ['contact-id', ' '],
    categories: [
      { id: 'category-id', name: 'Category' },
      { id: ' ', name: 'Ignored' }
    ]
  };
}

function sourceCodeForm(): SoftwareSourceCodeResourceMetadata {
  return {
    resource_type: 'software-source-code',
    name: 'Source code name',
    description: 'Source description',
    programming_language: 'TypeScript',
    keywords: ['source'],
    repository: ' ',
    license: null,
    software_requirements: '',
    runtime_platform: 'Node.js',
    main_entity_of_page: null,
    version: '2.0',
    creators: [{ id: 'creator-id', name: 'Creator' }],
    identifiers: [{ id: 'ignored-id', resource_id: 'ignored-resource-id', type: 'URL', value: ' ' }],
    contact_points: null,
    categories: [{ id: '', name: 'Ignored' }]
  };
}

describe('software save request mappers', () => {
  it('maps the application name and applies current blank/reference filtering', () => {
    expect(toSoftwareApplicationSaveRequest(applicationForm(), 4)).toEqual({
      resource_type: 'software-application',
      revision: 4,
      metadata: {
        name: 'Application name',
        description: 'Application description',
        keywords: ['catalogue'],
        license: undefined,
        version: '1.0',
        download_url: undefined,
        requirements: undefined,
        operating_system: 'Linux',
        main_entity_of_page: undefined,
        creators: ['creator-id'],
        identifiers: [{ resource_id: 'identifier-resource-id', type: 'DOI', value: '10.123/example' }],
        categories: ['category-id'],
        contact_points: ['contact-id']
      }
    });
  });

  it('maps the source-code name and applies current blank/reference filtering', () => {
    expect(toSoftwareSourceCodeSaveRequest(sourceCodeForm(), 5)).toEqual({
      resource_type: 'software-source-code',
      revision: 5,
      metadata: {
        name: 'Source code name',
        description: 'Source description',
        keywords: ['source'],
        repository: undefined,
        programming_language: 'TypeScript',
        license: undefined,
        software_requirements: undefined,
        runtime_platform: 'Node.js',
        main_entity_of_page: undefined,
        version: '2.0',
        creators: ['creator-id'],
        identifiers: [],
        categories: [],
        contact_points: []
      }
    });
  });
});

describe('isSoftwareDescriptionValid', () => {
  it('requires at least one non-whitespace description character for both software forms', () => {
    const application = applicationForm();
    const sourceCode = sourceCodeForm();

    expect(isSoftwareDescriptionValid(application)).toBe(true);
    expect(isSoftwareDescriptionValid(sourceCode)).toBe(true);

    application.description = '   ';
    sourceCode.description = '';
    expect(isSoftwareDescriptionValid(application)).toBe(false);
    expect(isSoftwareDescriptionValid(sourceCode)).toBe(false);
  });
});

describe('softwareRequiredFieldValidationIssues', () => {
  it('requires a non-blank title and description for both software types', () => {
    const application = applicationForm();
    application.name = ' ';
    application.description = '';
    const sourceCode = sourceCodeForm();
    sourceCode.name = '';
    sourceCode.description = '   ';

    const expected = [
      { label: 'Title', message: 'Title is required.', target: 'metadata.name' },
      { label: 'Description', message: 'Description is required.', target: 'metadata.description' }
    ];
    expect(softwareRequiredFieldValidationIssues(application)).toEqual(expected);
    expect(softwareRequiredFieldValidationIssues(sourceCode)).toEqual(expected);
  });
});

describe('software URL validation', () => {
  it('accepts blank or absolute HTTPS URLs and rejects other schemes and relative values', () => {
    const application = applicationForm();
    application.main_entity_of_page = 'https://example.org/application';
    application.download_url = 'ftp://example.org/download';
    const sourceCode = sourceCodeForm();
    sourceCode.repository = 'http://example.org/repository';

    expect(softwareApplicationUrlValidationIssues(application)).toEqual([expect.objectContaining({
      label: 'Download URL',
      target: 'metadata.download_url'
    })]);
    expect(softwareSourceCodeUrlValidationIssues(sourceCode)).toEqual([expect.objectContaining({
      label: 'Repository',
      target: 'metadata.repository'
    })]);
  });
});
