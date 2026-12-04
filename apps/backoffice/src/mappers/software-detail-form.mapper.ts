import type {
  ReplaceSoftwareApplicationDraftRequest,
  ReplaceSoftwareSourceCodeDraftRequest,
  SoftwareApplicationResourceMetadata,
  SoftwareSourceCodeResourceMetadata
} from '../../generated/backofficeSchemas';
import { httpUrlValidationIssue, type FormValidationIssue } from '../shared/http-url';

type SoftwareDetailForm =
  | SoftwareApplicationResourceMetadata
  | SoftwareSourceCodeResourceMetadata;

export function toSoftwareApplicationSaveRequest(
  form: SoftwareApplicationResourceMetadata,
  revision: number
): ReplaceSoftwareApplicationDraftRequest {
  return {
    resource_type: 'software-application',
    revision,
    metadata: {
      name: form.name,
      description: form.description,
      keywords: form.keywords,
      license: undefinedIfBlank(form.license),
      version: undefinedIfBlank(form.version),
      download_url: normalizedOptionalUrl(form.download_url),
      requirements: undefinedIfBlank(form.requirements),
      operating_system: undefinedIfBlank(form.operating_system),
      main_entity_of_page: normalizedOptionalUrl(form.main_entity_of_page),
      creators: form.creators.filter((creator) => hasIdentifierValue(creator.id)).map((creator) => creator.id),
      identifiers: form.identifiers
        .filter((identifier) => hasIdentifierValue(identifier.type) && hasIdentifierValue(identifier.value))
        .map((identifier) => ({
          resource_id: identifier.resource_id,
          type: identifier.type,
          value: identifier.value
        })),
      categories: form.categories.filter((category) => hasIdentifierValue(category.id)).map((category) => category.id),
      contact_points: (form.contact_points ?? []).filter(hasIdentifierValue)
    }
  };
}

export function toSoftwareSourceCodeSaveRequest(
  form: SoftwareSourceCodeResourceMetadata,
  revision: number
): ReplaceSoftwareSourceCodeDraftRequest {
  return {
    resource_type: 'software-source-code',
    revision,
    metadata: {
      name: form.name,
      description: form.description,
      keywords: form.keywords,
      repository: normalizedOptionalUrl(form.repository),
      programming_language: undefinedIfBlank(form.programming_language),
      license: undefinedIfBlank(form.license),
      software_requirements: undefinedIfBlank(form.software_requirements),
      runtime_platform: undefinedIfBlank(form.runtime_platform),
      main_entity_of_page: normalizedOptionalUrl(form.main_entity_of_page),
      version: undefinedIfBlank(form.version),
      creators: form.creators.filter((creator) => hasIdentifierValue(creator.id)).map((creator) => creator.id),
      identifiers: form.identifiers
        .filter((identifier) => hasIdentifierValue(identifier.type) && hasIdentifierValue(identifier.value))
        .map((identifier) => ({
          resource_id: identifier.resource_id,
          type: identifier.type,
          value: identifier.value
        })),
      categories: form.categories.filter((category) => hasIdentifierValue(category.id)).map((category) => category.id),
      contact_points: (form.contact_points ?? []).filter(hasIdentifierValue)
    }
  };
}

export function isSoftwareDescriptionValid(form: SoftwareDetailForm): boolean {
  return Boolean(form.description.trim());
}

export function softwareRequiredFieldValidationIssues(form: SoftwareDetailForm): FormValidationIssue[] {
  const issues: FormValidationIssue[] = [];
  if (!form.name.trim()) {
    issues.push({ label: 'Title', message: 'Title is required.', target: 'metadata.name' });
  }
  if (!form.description.trim()) {
    issues.push({ label: 'Description', message: 'Description is required.', target: 'metadata.description' });
  }
  return issues;
}

export function softwareApplicationUrlValidationIssues(
  form: SoftwareApplicationResourceMetadata
): FormValidationIssue[] {
  return [
    httpUrlValidationIssue(form.main_entity_of_page, 'Webpage', 'metadata.main_entity_of_page'),
    httpUrlValidationIssue(form.download_url, 'Download URL', 'metadata.download_url')
  ].filter((issue): issue is FormValidationIssue => issue !== null);
}

export function softwareSourceCodeUrlValidationIssues(
  form: SoftwareSourceCodeResourceMetadata
): FormValidationIssue[] {
  return [
    httpUrlValidationIssue(form.main_entity_of_page, 'Webpage', 'metadata.main_entity_of_page'),
    httpUrlValidationIssue(form.repository, 'Repository', 'metadata.repository')
  ].filter((issue): issue is FormValidationIssue => issue !== null);
}

function undefinedIfBlank(value: string | null | undefined): string | undefined {
  if (value == null) {
    return undefined;
  }

  return hasIdentifierValue(value) ? value : undefined;
}

function normalizedOptionalUrl(value: string | null | undefined): string | undefined {
  return value?.trim() || undefined;
}

function hasIdentifierValue(value: string | number | null | undefined): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}
