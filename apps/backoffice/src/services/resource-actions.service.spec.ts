import { HttpErrorResponse } from '@angular/common/http';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { of, Subject, throwError } from 'rxjs';
import { vi } from 'vitest';

import type { ResourceVersion, WriteResult } from '../../generated/backofficeSchemas';
import type { ResourceVersionContext, SaveResourceContext } from '../models/resource-actions';
import { ApiService } from './api.service';
import { GroupsStore } from '../stores/groups.store';
import { ResourceActionsService } from './resource-actions.service';
import { ToastService } from './toast.service';

describe('ResourceActionsService', () => {
  const context: ResourceVersionContext = {
    resourceType: 'dataset',
    resourceId: 'resource-id',
    versionId: 'version-id',
    groupId: 'group-id'
  };
  const apiService = {
    getResourceVersion: vi.fn(),
    saveResourceVersionDraft: vi.fn(),
    submitResourceVersion: vi.fn(),
    withdrawResourceVersion: vi.fn()
  };
  const toastService = {
    dismiss: vi.fn(),
    error: vi.fn(),
    success: vi.fn()
  };
  let service: ResourceActionsService;

  beforeEach(() => {
    vi.clearAllMocks();
    TestBed.configureTestingModule({
      providers: [
        { provide: ApiService, useValue: apiService },
        { provide: GroupsStore, useValue: { groups: signal([]) } },
        { provide: ToastService, useValue: toastService }
      ]
    });
    service = TestBed.inject(ResourceActionsService);
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('returns only lifecycle actions allowed by their individual permissions', () => {
    expect(service.sidebarActions('DRAFT', ['group.resource.edit']).map((action) => action.key)).toEqual(['save']);
    expect(service.sidebarActions('DRAFT', ['group.resource.submit']).map((action) => action.key)).toEqual(['submit']);
    expect(service.sidebarActions('SUBMITTED', ['group.resource.publish']).map((action) => action.key)).toEqual(['publish']);
    expect(service.sidebarActions('SUBMITTED', ['group.resource.reject']).map((action) => action.key)).toEqual(['reject']);
    expect(service.sidebarActions('SUBMITTED', ['group.resource.withdraw']).map((action) => action.key)).toEqual(['withdraw']);
    expect(service.sidebarActions('PUBLISHED', ['group.resource.create']).map((action) => action.key)).toEqual(['create-new-draft']);
    expect(service.sidebarActions('PUBLISHED', ['group.resource.unpublish']).map((action) => action.key)).toEqual(['archive']);
  });

  it('withdraws a submitted resource to draft', () => {
    apiService.withdrawResourceVersion.mockReturnValue(of({
      id: context.resourceId,
      resourceType: context.resourceType,
      status: 'DRAFT'
    }));

    service.withdraw(context, 'Resource title').subscribe();

    expect(apiService.withdrawResourceVersion).toHaveBeenCalledWith('dataset', 'resource-id', 'version-id');
    expect(toastService.success).toHaveBeenCalledWith('Successfully Withdrew Resource title to Draft');
  });

  it('tracks a pending action and disables the other lifecycle actions', () => {
    const request = new Subject<WriteResult>();
    apiService.submitResourceVersion.mockReturnValue(request);

    service.submit(context, 'Resource title').subscribe();

    expect(service.saving()).toBe(true);
    expect(service.sidebarActions('DRAFT', ['group.resource.edit', 'group.resource.submit']).every((action) => action.disabled)).toBe(true);

    request.next({ id: context.resourceId, resourceType: context.resourceType, status: 'SUBMITTED' });
    request.complete();

    expect(service.saving()).toBe(false);
    expect(toastService.success).toHaveBeenCalledWith('Successfully Submitted Resource title');
  });

  it('exposes action failures and clears the pending state', () => {
    apiService.submitResourceVersion.mockReturnValue(throwError(() => new Error('request failed')));
    vi.spyOn(console, 'error').mockImplementation(() => undefined);

    service.submit(context, 'Resource title').subscribe();

    expect(service.error()).toBe('Failed to submit resource version.');
    expect(service.saving()).toBe(false);
    expect(toastService.error).toHaveBeenCalledWith('Failed to submit resource version.');
    expect(toastService.success).not.toHaveBeenCalled();
  });

  it('shows a success notification after saving resource changes', () => {
    const saveContext: SaveResourceContext = {
      resourceType: 'software-application',
      resourceId: context.resourceId,
      versionId: context.versionId,
      targetStatus: 'draft',
      payload: {
        resource_type: 'software-application',
        revision: 1,
        metadata: { name: 'Application', description: 'Description' }
      }
    };
    const savedVersion: ResourceVersion = {
      resource_id: context.resourceId,
      id: context.versionId,
      revision: 1,
      status: 'DRAFT',
      created_by: 'user-id',
      group_id: context.groupId,
      group_name: 'Group',
      created_at: '2026-10-20T08:00:00Z',
      updated_at: '2026-10-20T08:00:00Z',
      metadata: {
        resource_type: 'software-application',
        name: 'Application',
        description: 'Description',
        keywords: [],
        creators: [],
        identifiers: [],
        contact_points: [],
        categories: []
      }
    };
    apiService.saveResourceVersionDraft.mockReturnValue(of(undefined));
    apiService.getResourceVersion.mockReturnValue(of(savedVersion));

    service.save(saveContext).subscribe();

    expect(toastService.success).toHaveBeenCalledWith('Resource changes saved successfully.');
  });

  it('saves and reloads the draft before submitting it', () => {
    const saveRequest = new Subject<void>();
    const savedVersion = datasetVersion();
    const submitResult: WriteResult = {
      id: context.resourceId,
      resourceType: context.resourceType,
      status: 'SUBMITTED'
    };
    apiService.saveResourceVersionDraft.mockReturnValue(saveRequest);
    apiService.getResourceVersion.mockReturnValue(of(savedVersion));
    apiService.submitResourceVersion.mockReturnValue(of(submitResult));
    const outcomes: unknown[] = [];

    service.saveAndSubmit(datasetSaveContext(), 'Resource title').subscribe((outcome) => outcomes.push(outcome));

    expect(apiService.submitResourceVersion).not.toHaveBeenCalled();
    expect(service.saving()).toBe(true);

    saveRequest.next();
    saveRequest.complete();

    expect(apiService.getResourceVersion).toHaveBeenCalledWith('dataset', 'resource-id', 'version-id');
    expect(apiService.submitResourceVersion).toHaveBeenCalledWith('dataset', 'resource-id', 'version-id');
    expect(outcomes).toEqual([{ savedVersion, submitResult }]);
    expect(service.saving()).toBe(false);
    expect(toastService.success).toHaveBeenCalledWith('Successfully Submitted Resource title');
  });

  it('does not submit when the preliminary save fails', () => {
    const error = new Error('save failed');
    apiService.saveResourceVersionDraft.mockReturnValue(throwError(() => error));
    vi.spyOn(console, 'error').mockImplementation(() => undefined);
    const outcomes: unknown[] = [];

    service.saveAndSubmit(datasetSaveContext(), 'Resource title').subscribe((outcome) => outcomes.push(outcome));

    expect(apiService.getResourceVersion).not.toHaveBeenCalled();
    expect(apiService.submitResourceVersion).not.toHaveBeenCalled();
    expect(outcomes).toEqual([{ savedVersion: null, submitResult: null }]);
    expect(service.error()).toBe('Failed to save resource version.');
    expect(toastService.error).toHaveBeenCalledWith('Failed to save resource version.', { duration: null });
    expect(toastService.success).not.toHaveBeenCalled();
  });

  it('keeps save validation errors visible and includes backend problem details', () => {
    const saveContext: SaveResourceContext = {
      resourceType: 'dataset',
      resourceId: context.resourceId,
      versionId: context.versionId,
      targetStatus: 'draft',
      payload: {
        resource_type: 'dataset',
        revision: 1,
        metadata: { title: 'Dataset', description: 'Description' }
      }
    };
    apiService.saveResourceVersionDraft.mockReturnValue(throwError(() => new HttpErrorResponse({
      status: 400,
      error: {
        type: 'validation_failed',
        title: 'Bad Request',
        status: 400,
        detail: 'Value must be valid WKT geometry.',
        instance: 'trace-id',
        target: 'metadata.spatial_coverage'
      }
    })));
    vi.spyOn(console, 'error').mockImplementation(() => undefined);

    service.save(saveContext).subscribe();

    expect(toastService.error).toHaveBeenCalledWith('Failed to save resource version.', {
      duration: null,
      issues: [{
        label: 'Spatial coverage',
        message: 'Value must be valid WKT geometry.',
        reference: 'trace-id',
        target: 'metadata.spatial_coverage'
      }]
    });
  });

  it('keeps client validation errors visible with navigable issues', () => {
    const issues = [{
      label: 'Quality annotation',
      message: 'Quality annotation must be an absolute HTTP(S) URL with a host.',
      target: 'metadata.quality_annotation'
    }];

    service.setValidationError('Fix invalid URLs before saving.', issues);

    expect(service.error()).toBe('Fix invalid URLs before saving.');
    expect(toastService.error).toHaveBeenCalledWith('Fix invalid URLs before saving.', {
      duration: null,
      issues
    });
  });
});

function datasetSaveContext(): SaveResourceContext {
  return {
    resourceType: 'dataset',
    resourceId: 'resource-id',
    versionId: 'version-id',
    targetStatus: 'draft',
    payload: {
      resource_type: 'dataset',
      revision: 1,
      metadata: { title: 'Dataset', description: 'Description' }
    }
  };
}

function datasetVersion(): ResourceVersion {
  return {
    resource_id: 'resource-id',
    id: 'version-id',
    revision: 2,
    status: 'DRAFT',
    created_by: 'user-id',
    group_id: 'group-id',
    group_name: 'Group',
    created_at: '2026-10-20T08:00:00Z',
    updated_at: '2026-10-20T08:00:00Z',
    metadata: {
      resource_type: 'dataset',
      title: 'Dataset',
      description: 'Description',
      keywords: [],
      distributions: [],
      persistent_identifiers: [],
      contact_points: [],
      providers: [],
      categories: []
    }
  };
}
