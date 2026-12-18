import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';
import { Observable, Subject, of, throwError } from 'rxjs';
import { vi } from 'vitest';

import type {
  DatasetResourceMetadata,
  DiscoveryResourceType,
  Group,
  ResourceVersion,
  ResourceVersionSummary,
  SoftwareApplicationResourceMetadata,
  User
} from '../../generated/backofficeSchemas';
import { ApiService, type ResourceVersionResponse } from '../services/api.service';
import type { DatasetDistributionForm } from '../models/dataset-detail-form';
import type { ResourceActionItem } from '../models/resource-actions';
import { DialogService } from '../services/dialog.service';
import { ResourceActionsService } from '../services/resource-actions.service';
import { ResourceCreationDialogService } from '../services/resource-creation-dialog.service';
import { ToastService } from '../services/toast.service';
import { CurrentUserStore } from './current-user.store';
import { ResourceDetailStore, type ResourceDetailRouteContext } from './resource-detail.store';

describe('ResourceDetailStore', () => {
  const datasetMetadata: DatasetResourceMetadata = {
    resource_type: 'dataset',
    title: 'Mapped dataset',
    description: 'Dataset description',
    keywords: ['earth', 'science'],
    distributions: [],
    persistent_identifiers: [],
    contact_points: [],
    providers: [],
    categories: []
  };
  const softwareMetadata: SoftwareApplicationResourceMetadata = {
    resource_type: 'software-application',
    name: 'Software name',
    description: 'Software description',
    keywords: ['tool'],
    creators: [],
    identifiers: [],
    contact_points: [],
    categories: []
  };
  const apiService = { getResourceVersion: vi.fn(), getUser: vi.fn(), listResourceVersions: vi.fn() };
  const dialogService = { dismiss: vi.fn(), prompt: vi.fn(), confirm: vi.fn() };
  const router = { navigate: vi.fn() };
  const actionError = signal('');
  const currentUserStore = {
    groupPermissions: vi.fn(() => ['group.resource.edit', 'group.resource.submit', 'group.resource.discard']),
    belongsToGroup: vi.fn(() => ({ status: 'ACTIVE' })),
    isAdmin: vi.fn(() => false),
    hasGlobalPermission: vi.fn((_permission: string) => false)
  };
  const resourceActions = {
    error: actionError.asReadonly(),
    saving: signal(false),
    publishing: signal(false),
    creatingDraft: signal(false),
    archiving: signal(false),
    rejecting: signal(false),
    reopening: signal(false),
    deleting: signal(false),
    clearError: vi.fn(() => actionError.set('')),
    setError: vi.fn((message: string) => actionError.set(message)),
    setValidationError: vi.fn((message: string) => actionError.set(message)),
    sidebarActions: vi.fn<(...args: unknown[]) => ResourceActionItem[]>(() => []),
    save: vi.fn(),
    saveAndSubmit: vi.fn(),
    submit: vi.fn(),
    publish: vi.fn(),
    reject: vi.fn(),
    reopen: vi.fn(),
    archive: vi.fn(),
    createDraft: vi.fn(),
    delete: vi.fn()
  };
  const copyGroups = signal<Group[]>([]);
  const resourceCreationDialog = { groups: copyGroups, openCopy: vi.fn() };
  const toastService = { dismiss: vi.fn() };
  let store: ResourceDetailStore;

  beforeEach(() => {
    vi.clearAllMocks();
    resourceActions.sidebarActions.mockReset().mockReturnValue([] as ResourceActionItem[]);
    resourceActions.save.mockReset();
    resourceActions.saveAndSubmit.mockReset();
    resourceActions.submit.mockReset();
    resourceActions.saving.set(false);
    actionError.set('');
    copyGroups.set([]);
    currentUserStore.groupPermissions.mockReturnValue(['group.resource.edit', 'group.resource.submit', 'group.resource.discard']);
    currentUserStore.belongsToGroup.mockReturnValue({ status: 'ACTIVE' });
    currentUserStore.isAdmin.mockReturnValue(false);
    currentUserStore.hasGlobalPermission.mockReturnValue(false);
    apiService.getResourceVersion.mockReturnValue(of(datasetVersion()));
    apiService.getUser.mockReturnValue(of(user()));
    apiService.listResourceVersions.mockReturnValue(of([]));
    TestBed.configureTestingModule({
      providers: [
        ResourceDetailStore,
        { provide: ApiService, useValue: apiService },
        { provide: DialogService, useValue: dialogService },
        { provide: ResourceActionsService, useValue: resourceActions },
        { provide: ResourceCreationDialogService, useValue: resourceCreationDialog },
        { provide: ToastService, useValue: toastService },
        { provide: CurrentUserStore, useValue: currentUserStore },
        { provide: Router, useValue: router }
      ]
    });
    store = TestBed.inject(ResourceDetailStore);
  });

  it('maps dataset state and derives presentation values', () => {
    store.load(context('dataset', 'dataset-id'));

    expect(store.loading()).toBe(false);
    expect(store.datasetVersion()?.status).toBe('DRAFT');
    expect(store.resourceVersion()).toBeNull();
    expect(store.datasetForm()?.title).toBe('Mapped dataset');
    expect(store.datasetForm()?.keywords).toEqual(['earth', 'science']);
    expect(store.title()).toBe('Mapped dataset');
    expect(store.keywords()).toEqual(['earth', 'science']);
    expect(store.navigationItems()[1]?.anchor).toBe('spatial-coverage');
    const webServiceNavigation = store.navigationItems()
      .find((item) => item.anchor === 'distributions')
      ?.children?.find((item) => item.anchor === 'web-service');
    expect(webServiceNavigation?.children?.map((item) => item.anchor)).toEqual([
      'webservice-parameters',
      'webservice-documentation',
      'webservice-provider',
      'webservice-contact-points'
    ]);
  });

  it('resolves a rejection author for dataset versions', () => {
    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({
      status: 'REJECTED',
      rejected_by: 'reviewer-id',
      rejected_at: '2026-03-01T12:00:00Z',
      rejection_note: 'Please update the metadata.'
    })));

    store.load(context('dataset', 'dataset-id'));

    expect(apiService.getUser).toHaveBeenCalledWith('reviewer-id');
    expect(store.rejectionAuthorName()).toBe('Review User');
  });

  it('resolves a rejection author for software versions', () => {
    apiService.getResourceVersion.mockReturnValue(of(softwareVersion({
      status: 'REJECTED',
      rejected_by: 'reviewer-id',
      rejected_at: '2026-03-01T12:00:00Z',
      rejection_note: 'Please update the metadata.'
    })));

    store.load(context('software-application', 'software-id'));

    expect(apiService.getUser).toHaveBeenCalledWith('reviewer-id');
    expect(store.rejectionAuthorName()).toBe('Review User');
  });

  it('keeps a rejected detail available when its author cannot be resolved', () => {
    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({
      status: 'REJECTED',
      rejected_by: 'missing-user',
      rejection_note: 'Please update the metadata.'
    })));
    apiService.getUser.mockReturnValue(throwError(() => new Error('Not found')));

    store.load(context('dataset', 'dataset-id'));

    expect(store.loadError()).toBe('');
    expect(store.datasetVersion()?.status).toBe('REJECTED');
    expect(store.rejectionAuthorName()).toBe('missing-user');
  });

  it('builds invalid distribution payloads for backend validation', () => {
    store.load(context('dataset', 'dataset-id'));
    store.updateDatasetDistributions([{
      kind: 'downloadable-file',
      title: '',
      description: '',
      license: '',
      byteSize: '',
      type: 'DOWNLOADABLE_FILE',
      downloadableFile: { url: '', format: '' }
    }]);

    const saveContext = store.buildSaveContext();
    expect(saveContext).not.toBeNull();
    expect(saveContext?.payload).toMatchObject({
      metadata: {
        distributions: [{ title: '', description: undefined }]
      }
    });
  });

  it('blocks invalid metadata URLs and exposes targeted validation issues', () => {
    store.load(context('dataset', 'dataset-id'));
    const form = structuredClone(store.datasetForm()!);
    form.qualityAnnotation = 'ftp://example.org/quality';
    store.setDatasetForm(form);

    store.save();

    expect(resourceActions.setValidationError).toHaveBeenCalledWith('Fix invalid fields before saving.', [{
      label: 'Quality annotation',
      message: 'Quality annotation must be an absolute HTTPS URL with a host.',
      target: 'metadata.quality_annotation'
    }]);
    expect(resourceActions.save).not.toHaveBeenCalled();
  });

  it('blocks blank dataset title and description with targeted validation issues', () => {
    resourceActions.sidebarActions.mockReturnValue([
      { key: 'save', label: 'Save' },
      { key: 'submit', label: 'Submit' }
    ] as ResourceActionItem[]);
    store.load(context('dataset', 'dataset-id'));
    const form = structuredClone(store.datasetForm()!);
    form.title = ' ';
    form.description = '';
    store.setDatasetForm(form);

    store.save();

    expect(resourceActions.setValidationError).toHaveBeenCalledWith('Fix invalid fields before saving.', [
      { label: 'Title', message: 'Title is required.', target: 'metadata.title' },
      { label: 'Description', message: 'Description is required.', target: 'metadata.description' }
    ]);
    expect(resourceActions.save).not.toHaveBeenCalled();
    expect(store.sidebarActions().find((action) => action.key === 'submit')).toMatchObject({
      disabled: true,
      disabledReason: 'Submit will be available after the next successful save.'
    });
  });

  it('blocks saving an incomplete dataset persistent identifier', () => {
    store.load(context('dataset', 'dataset-id'));
    const form = structuredClone(store.datasetForm()!);
    form.persistentIdentifiers = [{ type: 'DOI', value: '' }];
    store.setDatasetForm(form);

    store.save();

    expect(resourceActions.setValidationError).toHaveBeenCalledWith('Fix invalid fields before saving.', [{
      label: 'Persistent identifier 1',
      message: 'Persistent identifier 1 requires both type and value.',
      target: 'metadata.persistent_identifiers.0.value'
    }]);
    expect(resourceActions.save).not.toHaveBeenCalled();
  });

  it('blocks saving an empty dataset persistent identifier row', () => {
    store.load(context('dataset', 'dataset-id'));
    const form = structuredClone(store.datasetForm()!);
    form.persistentIdentifiers = [{ type: '', value: '' }];
    store.setDatasetForm(form);

    store.save();

    expect(resourceActions.setValidationError).toHaveBeenCalledWith('Fix invalid fields before saving.', [{
      label: 'Persistent identifier 1',
      message: 'Persistent identifier 1 requires both type and value.',
      target: 'metadata.persistent_identifiers.0.type'
    }]);
    expect(resourceActions.save).not.toHaveBeenCalled();
  });

  it('blocks saving when Updated is before Created', () => {
    store.load(context('dataset', 'dataset-id'));
    const form = structuredClone(store.datasetForm()!);
    form.created = '2026-01-02T12:00:00';
    form.updated = '2026-01-01T12:00:00';
    store.setDatasetForm(form);

    store.save();

    expect(resourceActions.setValidationError).toHaveBeenCalledWith('Fix invalid fields before saving.', [{
      label: 'Updated',
      message: 'Updated date must be after or equal to Created date.',
      target: 'metadata.updated'
    }]);
    expect(resourceActions.save).not.toHaveBeenCalled();
  });

  it('updates the Created/Updated warning after in-place General Information edits', () => {
    store.load(context('dataset', 'dataset-id'));
    expect(store.createdUpdatedWarningKind()).toBe('none');

    const form = store.datasetForm()!;
    form.created = '2026-01-02T12:00:00';
    form.updated = '2026-01-01T12:00:00';
    store.setDatasetForm(form);

    expect(store.createdUpdatedWarningKind()).toBe('error');
    expect(store.createdUpdatedWarningMessage()).toBe(
      'Updated date must be after or equal to Created date.'
    );
  });

  it('blocks saving an incomplete software persistent identifier', () => {
    apiService.getResourceVersion.mockReturnValue(of(softwareVersion()));
    store.load(context('software-application', 'software-id'));
    const form = structuredClone(store.softwareApplicationForm()!);
    form.identifiers = [{
      id: 'identifier-id',
      resource_id: 'identifier-resource-id',
      type: '',
      value: '10.123/example'
    }];
    store.updateSoftwareApplicationForm(form);

    store.save();

    expect(resourceActions.setValidationError).toHaveBeenCalledWith('Fix invalid fields before saving.', [{
      label: 'Persistent identifier 1',
      message: 'Persistent identifier 1 requires both type and value.',
      target: 'metadata.identifiers.0.type'
    }]);
    expect(resourceActions.save).not.toHaveBeenCalled();
  });

  it('blocks blank software title and description with targeted validation issues', () => {
    apiService.getResourceVersion.mockReturnValue(of(softwareVersion()));
    store.load(context('software-application', 'software-id'));
    const form = structuredClone(store.softwareApplicationForm()!);
    form.name = ' ';
    form.description = '';
    store.updateSoftwareApplicationForm(form);

    store.save();

    expect(resourceActions.setValidationError).toHaveBeenCalledWith('Fix invalid fields before saving.', [
      { label: 'Title', message: 'Title is required.', target: 'metadata.name' },
      { label: 'Description', message: 'Description is required.', target: 'metadata.description' }
    ]);
    expect(resourceActions.save).not.toHaveBeenCalled();
  });

  it('disables submit after a failed save until a later save succeeds', () => {
    resourceActions.sidebarActions.mockReturnValue([
      { key: 'save', label: 'Save' },
      { key: 'submit', label: 'Submit' }
    ] as ResourceActionItem[]);
    resourceActions.save
      .mockReturnValueOnce(of(null))
      .mockReturnValueOnce(of(datasetVersion({ revision: 2 })));
    store.load(context('dataset', 'dataset-id'));

    store.save();

    expect(store.sidebarActions().find((action) => action.key === 'submit')?.disabled).toBe(true);
    store.submit();
    expect(resourceActions.saveAndSubmit).not.toHaveBeenCalled();

    store.save();

    expect(store.sidebarActions().find((action) => action.key === 'submit')?.disabled).not.toBe(true);
  });

  it('saves the current form values before submitting', () => {
    const savedVersion = datasetVersion({
      revision: 2,
      metadata: { ...datasetMetadata, title: 'Updated before submit' }
    });
    resourceActions.saveAndSubmit.mockReturnValue(of({
      savedVersion,
      submitResult: { id: 'dataset-id', resourceType: 'dataset', status: 'SUBMITTED' }
    }));
    store.load(context('dataset', 'dataset-id'));
    const loadedRevision = store.datasetVersion()?.revision;
    const form = structuredClone(store.datasetForm()!);
    form.title = 'Updated before submit';
    store.setDatasetForm(form);

    store.submit();

    expect(resourceActions.saveAndSubmit).toHaveBeenCalledWith(
      expect.objectContaining({
        resourceType: 'dataset',
        resourceId: 'dataset-id',
        versionId: 'version-id',
        payload: expect.objectContaining({
          revision: loadedRevision,
          metadata: expect.objectContaining({ title: 'Updated before submit' })
        })
      }),
      'Updated before submit'
    );
    expect(apiService.getResourceVersion).toHaveBeenCalledTimes(2);
  });

  it('resolves a newly created selected distribution to its backend resource id after save', () => {
    const distributions: Array<Extract<DatasetDistributionForm, { kind: 'downloadable-file' }>> = ['First', 'Second', 'Third'].map((title) => ({
      kind: 'downloadable-file',
      type: 'DOWNLOADABLE_FILE',
      title,
      description: `${title} distribution`,
      license: '',
      byteSize: '',
      downloadableFile: {
        url: `https://example.test/${title.toLowerCase()}`,
        format: 'text/csv'
      }
    }));
    store.load(context('dataset', 'dataset-id'));
    store.updateDatasetDistributions(distributions);
    store.selectDistribution(distributions[2]);
    distributions[2].title = 'Updated Third';
    distributions[2].description = 'Updated third distribution';
    distributions[2].downloadableFile.url = 'https://example.test/updated-third';
    const savedDistributions = [distributions[1], distributions[2], distributions[0]].map((distribution, index) => ({
      id: `distribution-version-${index}`,
      resource_id: `${distribution.title.toLowerCase().replaceAll(' ', '-')}-resource-id`,
      title: distribution.title,
      description: distribution.description,
      type: 'DOWNLOADABLE_FILE' as const,
      downloadable_file: { ...distribution.downloadableFile }
    }));
    resourceActions.save.mockReturnValue(of(datasetVersion({
      revision: 2,
      metadata: { ...datasetMetadata, distributions: savedDistributions }
    })));

    store.save();

    expect(store.selectedDistributionResourceId()).toBe('updated-third-resource-id');
    expect(store.datasetForm()?.distributions.map((distribution) => distribution.title))
      .toEqual(['Second', 'Updated Third', 'First']);

    store.load(context('dataset', 'another-dataset-id'));
    expect(store.selectedDistributionResourceId()).toBeNull();
  });

  it('submits without saving when the user has submit permission only', () => {
    currentUserStore.groupPermissions.mockReturnValue(['group.resource.submit']);
    resourceActions.submit.mockReturnValue(of({
      id: 'dataset-id',
      resourceType: 'dataset',
      status: 'SUBMITTED'
    }));
    store.load(context('dataset', 'dataset-id'));

    store.submit();

    expect(resourceActions.saveAndSubmit).not.toHaveBeenCalled();
    expect(resourceActions.submit).toHaveBeenCalledWith(expect.objectContaining({
      resourceType: 'dataset',
      resourceId: 'dataset-id',
      versionId: 'version-id'
    }), 'Mapped dataset');
    expect(apiService.getResourceVersion).toHaveBeenCalledTimes(2);
  });

  it('disables submit when its preliminary save fails', () => {
    resourceActions.sidebarActions.mockReturnValue([
      { key: 'save', label: 'Save' },
      { key: 'submit', label: 'Submit' }
    ] as ResourceActionItem[]);
    resourceActions.saveAndSubmit.mockReturnValue(of({ savedVersion: null, submitResult: null }));
    store.load(context('dataset', 'dataset-id'));

    store.submit();

    expect(apiService.getResourceVersion).toHaveBeenCalledTimes(1);
    expect(store.sidebarActions().find((action) => action.key === 'submit')).toMatchObject({
      disabled: true,
      disabledReason: 'Submit will be available after the next successful save.'
    });
  });

  it('keeps the saved revision when submit fails after a successful save', () => {
    resourceActions.sidebarActions.mockReturnValue([
      { key: 'save', label: 'Save' },
      { key: 'submit', label: 'Submit' }
    ] as ResourceActionItem[]);
    resourceActions.saveAndSubmit.mockReturnValue(of({
      savedVersion: datasetVersion({ revision: 2 }),
      submitResult: null
    }));
    store.load(context('dataset', 'dataset-id'));

    store.submit();

    expect(store.datasetVersion()?.revision).toBe(2);
    expect(apiService.getResourceVersion).toHaveBeenCalledTimes(1);
    expect(store.sidebarActions().find((action) => action.key === 'submit')?.disabled).not.toBe(true);
  });

  it('disables editing while save or submit is pending', () => {
    store.load(context('dataset', 'dataset-id'));
    expect(store.canEdit()).toBe(true);

    resourceActions.saving.set(true);

    expect(store.canEdit()).toBe(false);
  });

  it('ignores a failed save after navigating to another resource', () => {
    const saveRequest = new Subject<ResourceVersion | null>();
    resourceActions.sidebarActions.mockReturnValue([
      { key: 'save', label: 'Save' },
      { key: 'submit', label: 'Submit' }
    ] as ResourceActionItem[]);
    resourceActions.save.mockReturnValue(saveRequest);
    store.load(context('dataset', 'first-resource'));
    store.save();

    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({
      resource_id: 'second-resource',
      id: 'second-version'
    })));
    store.load({
      ...context('dataset', 'second-resource'),
      versionId: 'second-version'
    });
    saveRequest.next(null);

    expect(store.context()?.resourceId).toBe('second-resource');
    expect(store.sidebarActions().find((action) => action.key === 'submit')?.disabled).not.toBe(true);
  });

  it('ignores a late failed save after reopening the same resource version', () => {
    const saveRequest = new Subject<ResourceVersion | null>();
    resourceActions.sidebarActions.mockReturnValue([
      { key: 'save', label: 'Save' },
      { key: 'submit', label: 'Submit' }
    ] as ResourceActionItem[]);
    resourceActions.save.mockReturnValue(saveRequest);
    const firstContext = context('dataset', 'same-resource');
    store.load(firstContext);
    store.save();

    store.clear();
    store.load(firstContext);
    saveRequest.next(null);

    expect(store.context()?.resourceId).toBe('same-resource');
    expect(store.sidebarActions().find((action) => action.key === 'submit')?.disabled).not.toBe(true);
  });

  it('does not replace a new load error with a stale successful save', () => {
    const saveRequest = new Subject<ResourceVersion | null>();
    resourceActions.save.mockReturnValue(saveRequest);
    const firstContext = context('dataset', 'same-resource');
    store.load(firstContext);
    store.save();

    apiService.getResourceVersion.mockReturnValue(throwError(() => new Error('Reload failed')));
    store.load(firstContext);
    saveRequest.next(datasetVersion({ resource_id: 'same-resource' }));

    expect(store.loadError()).toBe('Failed to load resource version.');
    expect(store.datasetVersion()).toBeNull();
  });

  it('cancels the first request when a second load starts', () => {
    const first = trackedRequest();
    const second = new Subject<ResourceVersionResponse<DiscoveryResourceType>>();
    apiService.getResourceVersion.mockReturnValueOnce(first.observable).mockReturnValueOnce(second);

    store.load(context('dataset', 'first'));
    store.load(context('dataset', 'second'));

    expect(first.unsubscribed()).toBe(true);
    first.subject.next(datasetVersion({ resource_id: 'first', metadata: { ...datasetMetadata, title: 'Stale' } }));
    second.next(datasetVersion({ resource_id: 'second', metadata: { ...datasetMetadata, title: 'Current' } }));

    expect(store.datasetVersion()?.resource_id).toBe('second');
    expect(store.title()).toBe('Current');
  });

  it('clear cancels a pending request and prevents stale state', () => {
    const request = trackedRequest();
    apiService.getResourceVersion.mockReturnValue(request.observable);

    store.load(context('dataset', 'dataset-id'));
    expect(store.loading()).toBe(true);
    store.clear();
    request.subject.next(datasetVersion());

    expect(request.unsubscribed()).toBe(true);
    expect(store.loading()).toBe(false);
    expect(store.context()).toBeNull();
    expect(store.datasetVersion()).toBeNull();
  });

  it('builds software application state with an isolated plain-object form', () => {
    const version = softwareVersion();
    apiService.getResourceVersion.mockReturnValue(of(version));

    store.load(context('software-application', 'software-id'));

    expect(store.datasetVersion()).toBeNull();
    expect(store.resourceVersion()).toBe(version);
    expect(store.softwareApplicationForm()).toEqual(softwareMetadata);
    expect(store.softwareApplicationForm()).not.toBe(softwareMetadata);
    expect(store.softwareSourceCodeForm()).toBeNull();
    expect(store.rootLabel()).toBe('Software Application');
  });

  it('derives capabilities from effective group permissions', () => {
    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({ status: 'SUBMITTED' })));
    currentUserStore.groupPermissions.mockReturnValue(['group.resource.publish', 'group.resource.reject']);

    store.load(context('dataset', 'dataset-id'));

    expect(store.capabilities().publish).toBe(true);
    expect(store.capabilities().reject).toBe(true);
    expect(store.canEdit()).toBe(false);
    expect(store.sidebarActions()).toEqual([]);
    expect(resourceActions.sidebarActions).toHaveBeenCalledWith('SUBMITTED', ['group.resource.publish', 'group.resource.reject']);
  });

  it('opens copy selection for a published resource when a writable target exists', () => {
    copyGroups.set([{ id: 'target-group', name: 'Target Group', position: 0, concept_id: 'data-concept' }]);
    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({
      status: 'PUBLISHED',
      resource_id: 'published-resource',
      group_id: 'source-group'
    })));
    store.load({ ...context('dataset', 'published-resource'), groupId: 'source-group', sectionPath: 'data' });

    expect(store.canCopy()).toBe(true);
    store.copy();

    expect(resourceCreationDialog.openCopy).toHaveBeenCalledWith(
      'dataset',
      'published-resource',
      'source-group',
      'data'
    );
  });

  it('enables version history for draft, submitted, and accessible published and archived versions', () => {
    expect(store.canViewHistory()).toBe(false);

    store.load(context('dataset', 'dataset-id'));
    expect(store.canViewHistory()).toBe(true);

    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({ status: 'SUBMITTED' })));
    store.load(context('dataset', 'dataset-id'));
    expect(store.canViewHistory()).toBe(true);

    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({ status: 'PUBLISHED' })));
    store.load(context('dataset', 'dataset-id'));
    expect(store.canViewHistory()).toBe(true);

    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({ status: 'ARCHIVED' })));
    store.load(context('dataset', 'dataset-id'));
    expect(store.canViewHistory()).toBe(true);
  });

  it('hides published version history for users outside the resource group', () => {
    currentUserStore.belongsToGroup.mockReturnValue({ status: 'null' });
    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({ status: 'PUBLISHED' })));

    store.load(context('dataset', 'dataset-id'));

    expect(store.canViewHistory()).toBe(false);
  });

  it('shows published version history to admins outside the resource group', () => {
    currentUserStore.belongsToGroup.mockReturnValue({ status: 'null' });
    currentUserStore.isAdmin.mockReturnValue(true);
    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({ status: 'PUBLISHED' })));

    store.load(context('dataset', 'dataset-id'));

    expect(store.canViewHistory()).toBe(true);
  });

  it('shows published version history to global resource readers outside the resource group', () => {
    currentUserStore.belongsToGroup.mockReturnValue({ status: 'null' });
    currentUserStore.hasGlobalPermission.mockImplementation(
      (permission) => permission === 'global.resource.read'
    );
    apiService.getResourceVersion.mockReturnValue(of(datasetVersion({ status: 'PUBLISHED' })));

    store.load(context('dataset', 'dataset-id'));

    expect(store.canViewHistory()).toBe(true);
    expect(currentUserStore.hasGlobalPermission).toHaveBeenCalledWith('global.resource.read');
  });

  it('loads and sorts version history using the loaded resource identity', () => {
    apiService.getResourceVersion.mockReturnValue(
      of(datasetVersion({ resource_id: 'loaded-resource', group_id: 'loaded-group' }))
    );
    apiService.listResourceVersions.mockReturnValue(
      of([
        versionSummary('older', { resource_id: 'loaded-resource', updated_at: '2026-01-01T00:00:00Z' }),
        versionSummary('newer', { resource_id: 'loaded-resource', updated_at: '2026-03-01T00:00:00Z' })
      ])
    );

    store.load({ ...context('dataset', 'route-resource'), groupId: 'route-group' });
    store.openVersionHistory();

    expect(apiService.listResourceVersions).toHaveBeenCalledWith('dataset', 'loaded-resource');
    expect(toastService.dismiss).toHaveBeenCalledOnce();
    expect(store.historyOpen()).toBe(true);
    expect(store.historyLoading()).toBe(false);
    expect(store.historyItems().map((item) => item.id)).toEqual(['newer', 'older']);
  });

  it('dismisses the current toast before opening the delete draft dialog', async () => {
    dialogService.confirm.mockResolvedValue(false);
    store.load(context('dataset', 'dataset-id'));

    await store.openDeleteDialog();

    expect(toastService.dismiss).toHaveBeenCalledOnce();
    expect(dialogService.confirm).toHaveBeenCalledWith(expect.objectContaining({
      title: 'Delete this draft?'
    }));
  });

  it('selects at most two versions and enables comparison for exactly two', () => {
    store.load(context('dataset', 'dataset-id'));
    store.toggleVersionSelection('first');
    expect(store.canCompareVersions()).toBe(false);
    store.toggleVersionSelection('second');

    expect(store.selectedVersionIds()).toEqual(['first', 'second']);
    expect(store.canCompareVersions()).toBe(true);
    expect(store.isVersionSelected('first')).toBe(true);
    expect(store.isVersionSelectionDisabled('third')).toBe(true);

    store.toggleVersionSelection('third');
    expect(store.selectedVersionIds()).toEqual(['first', 'second']);

    store.toggleVersionSelection('first');
    expect(store.selectedVersionIds()).toEqual(['second']);
    expect(store.canCompareVersions()).toBe(false);
    expect(store.isVersionSelectionDisabled('third')).toBe(false);
  });

  it('navigates with the oldest selected version on the left and closes history', () => {
    apiService.getResourceVersion.mockReturnValue(
      of(datasetVersion({ resource_id: 'loaded-resource', group_id: 'loaded-group' }))
    );
    apiService.listResourceVersions.mockReturnValue(of([
      versionSummary('version-left', {
        created_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-03-01T00:00:00Z'
      }),
      versionSummary('version-right', {
        created_at: '2026-02-01T00:00:00Z',
        updated_at: '2026-02-01T00:00:00Z'
      })
    ]));
    store.load({ ...context('dataset', 'route-resource'), sectionPath: 'data-section' });
    store.openVersionHistory();
    store.toggleVersionSelection('version-right');
    store.toggleVersionSelection('version-left');

    store.compareSelectedVersions();

    expect(router.navigate).toHaveBeenCalledWith(['/', 'data-section', 'loaded-resource', 'compare'], {
      queryParams: {
        leftVersionId: 'version-left',
        rightVersionId: 'version-right',
        sourceVersionId: 'version-id',
        groupId: 'loaded-group',
        dataType: 'dataset',
        returnUrl: '/data?groupId=group-id'
      }
    });
    expect(store.historyOpen()).toBe(false);
    expect(store.selectedVersionIds()).toEqual([]);
  });

  it('reports history errors and cancels pending history on close and load', () => {
    const first = trackedVersionHistoryRequest();
    apiService.listResourceVersions.mockReturnValueOnce(first.observable);
    store.load(context('dataset', 'dataset-id'));
    store.openVersionHistory();

    store.closeVersionHistory();
    expect(first.unsubscribed()).toBe(true);
    expect(store.historyLoading()).toBe(false);

    apiService.listResourceVersions.mockReturnValueOnce(throwError(() => new Error('network')));
    store.openVersionHistory();
    expect(store.historyError()).toBe('Failed to load version history.');

    const second = trackedVersionHistoryRequest();
    apiService.listResourceVersions.mockReturnValueOnce(second.observable);
    store.openVersionHistory();
    store.load(context('dataset', 'replacement'));
    expect(second.unsubscribed()).toBe(true);
    expect(store.historyOpen()).toBe(false);
    expect(store.historyError()).toBe('');
  });

  function context(resourceType: DiscoveryResourceType, resourceId: string): ResourceDetailRouteContext {
    return {
      resourceType,
      resourceId,
      versionId: 'version-id',
      groupId: 'group-id',
      sectionPath: resourceType === 'dataset' ? 'data' : 'software',
      returnUrl: '/data?groupId=group-id'
    };
  }

  function datasetVersion(overrides: Partial<ResourceVersion> = {}): ResourceVersionResponse<'dataset'> {
    return {
      resource_id: 'dataset-id',
      id: 'version-id',
      revision: 3,
      status: 'DRAFT',
      created_by: 'user',
      group_id: 'group-id',
      group_name: 'Group',
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      metadata: datasetMetadata,
      ...overrides
    } as ResourceVersionResponse<'dataset'>;
  }

  function softwareVersion(
    overrides: Partial<ResourceVersion> = {}
  ): ResourceVersionResponse<'software-application'> {
    return {
      resource_id: 'software-id',
      id: 'version-id',
      revision: 1,
      status: 'DRAFT',
      created_by: 'user',
      group_id: 'group-id',
      group_name: 'Group',
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      metadata: softwareMetadata,
      ...overrides
    } as ResourceVersionResponse<'software-application'>;
  }

  function user(): User {
    return {
      id: 'reviewer-id',
      email: 'review.user@example.com',
      given_name: 'Review',
      family_name: 'User',
      status: 'ACTIVE',
      global_roles: [],
      global_granted_permissions: [],
      global_role_permissions: [],
      memberships: [],
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z'
    };
  }

  function versionSummary(
    versionId: string,
    overrides: Partial<ResourceVersionSummary> = {}
  ): ResourceVersionSummary {
    return {
      resource_type: 'dataset',
      resource_id: 'dataset-id',
      id: versionId,
      revision: 1,
      name: `Version ${versionId}`,
      status: 'DRAFT',
      created_by: 'user',
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-02-01T00:00:00Z',
      ...overrides
    } as ResourceVersionSummary;
  }

  function trackedVersionHistoryRequest(): {
    observable: Observable<ResourceVersionSummary[]>;
    unsubscribed: () => boolean;
  } {
    let wasUnsubscribed = false;
    return {
      observable: new Observable(() => () => {
        wasUnsubscribed = true;
      }),
      unsubscribed: () => wasUnsubscribed
    };
  }

  function trackedRequest(): {
    observable: Observable<ResourceVersionResponse<DiscoveryResourceType>>;
    subject: Subject<ResourceVersionResponse<DiscoveryResourceType>>;
    unsubscribed: () => boolean;
  } {
    const subject = new Subject<ResourceVersionResponse<DiscoveryResourceType>>();
    let wasUnsubscribed = false;
    return {
      observable: new Observable((subscriber) => {
        const subscription = subject.subscribe(subscriber);
        return () => {
          wasUnsubscribed = true;
          subscription.unsubscribe();
        };
      }),
      subject,
      unsubscribed: () => wasUnsubscribed
    };
  }
});
