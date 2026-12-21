import { DestroyRef, Injectable, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router } from '@angular/router';
import { EMPTY, Subject, Subscription, catchError, map, of, switchMap } from 'rxjs';

import type {
  DiscoveryResourceType,
  ResourceVersion,
  ResourceVersionSummary,
  SoftwareApplicationResourceMetadata,
  SoftwareSourceCodeResourceMetadata,
  VersioningStatus
} from '../../generated/backofficeSchemas';
import {
  createdUpdatedWarningKind,
  createdUpdatedWarningMessage,
  datasetDateValidationIssues,
  datasetParameterDefaultValidationIssues,
  datasetRequiredFieldValidationIssues,
  datasetUrlValidationIssues,
  temporalWarningKind,
  temporalWarningMessage,
  toDatasetDetailForm,
  toDatasetSaveRequest
} from '../mappers/dataset-detail-form.mapper';
import {
  softwareApplicationUrlValidationIssues,
  softwareRequiredFieldValidationIssues,
  softwareSourceCodeUrlValidationIssues,
  toSoftwareApplicationSaveRequest,
  toSoftwareSourceCodeSaveRequest
} from '../mappers/software-detail-form.mapper';
import type {
  DatasetCategoryForm,
  DatasetDetailForm,
  DatasetDistributionForm,
  DatasetGeologicalTemporalForm,
  DatasetProviderForm,
  DatasetSpatialForm,
  DatasetTemporalForm,
  DatasetWebServiceContactPointForm
} from '../models/dataset-detail-form';
import type {
  ResourceActionItem,
  ResourceActionKey,
  ResourceVersionContext,
  SaveResourceContext
} from '../models/resource-actions';
import { resourceCapabilities } from '../models/resource-capabilities';
import { orderVersionsByCreatedAt } from '../models/resource-version-comparison';
import type { FormValidationIssue } from '../shared/http-url';
import { ApiService, type ResourceVersionResponse } from '../services/api.service';
import { DialogService } from '../services/dialog.service';
import { ResourceActionsService } from '../services/resource-actions.service';
import { ResourceCreationDialogService } from '../services/resource-creation-dialog.service';
import { ToastService } from '../services/toast.service';
import { CurrentUserStore } from './current-user.store';

export type ResourceDetailRouteContext = {
  resourceType: DiscoveryResourceType;
  resourceId: string;
  versionId: string;
  groupId: string;
  sectionPath: string;
  returnUrl: string;
};

export type ResourceDetailNavigationItem = {
  label: string;
  anchor: string;
  children?: ResourceDetailNavigationItem[];
};

type SoftwareResourceType = 'software-application' | 'software-source-code';
type SoftwareResourceVersion = ResourceVersionResponse<SoftwareResourceType>;

type LoadedDatasetState = {
  kind: 'loaded-dataset';
  context: ResourceDetailRouteContext;
  version: ResourceVersionResponse<'dataset'>;
  form: DatasetDetailForm;
  rejectionAuthorName: string | null;
};

type LoadedSoftwareState = {
  kind: 'loaded-software';
  context: ResourceDetailRouteContext;
  version: SoftwareResourceVersion;
  applicationForm: SoftwareApplicationResourceMetadata | null;
  sourceCodeForm: SoftwareSourceCodeResourceMetadata | null;
  rejectionAuthorName: string | null;
};

type ResourceDetailState =
  | { kind: 'idle' }
  | { kind: 'loading'; context: ResourceDetailRouteContext }
  | { kind: 'error'; context: ResourceDetailRouteContext; message: string }
  | LoadedDatasetState
  | LoadedSoftwareState;

type LoadCommand =
  | { kind: 'load'; context: ResourceDetailRouteContext }
  | { kind: 'clear' };

const DATASET_NAVIGATION_ITEMS: ResourceDetailNavigationItem[] = [
  { label: 'General Information', anchor: 'general-information' },
  { label: 'Spatial Coverage', anchor: 'spatial-coverage' },
  { label: 'Temporal Coverage', anchor: 'temporal-coverage' },
  { label: 'Persistent Identifiers', anchor: 'persistent-identifiers' },
  { label: 'Contact Points', anchor: 'contact-points' },
  { label: 'Providers', anchor: 'providers' },
  { label: 'Categories', anchor: 'categories' },
  {
    label: 'Distributions',
    anchor: 'distributions',
    children: [
      {
        label: 'Web Service',
        anchor: 'web-service',
        children: [
          { label: 'Parameters', anchor: 'webservice-parameters' },
          { label: 'Documentation', anchor: 'webservice-documentation' },
          { label: 'Provider', anchor: 'webservice-provider' },
          { label: 'Contact Points', anchor: 'webservice-contact-points' }
        ]
      }
    ]
  }
];

const SOFTWARE_NAVIGATION_ITEMS: ResourceDetailNavigationItem[] = [
  { label: 'General Information', anchor: 'general-information' },
  { label: 'Persistent Identifiers', anchor: 'persistent-identifiers' },
  { label: 'Contact Points', anchor: 'contact-points' },
  { label: 'Categories', anchor: 'categories' }
];

export function resourceDetailNavigationItems(
  resourceType: DiscoveryResourceType
): ResourceDetailNavigationItem[] {
  return resourceType === 'dataset' ? DATASET_NAVIGATION_ITEMS : SOFTWARE_NAVIGATION_ITEMS;
}

export function resourceDetailRootLabel(resourceType: DiscoveryResourceType): string {
  switch (resourceType) {
    case 'dataset':
      return 'Dataset';
    case 'software-application':
      return 'Software Application';
    case 'software-source-code':
      return 'Software Source Code';
  }
}

@Injectable()
export class ResourceDetailStore {
  private readonly apiService = inject(ApiService);
  private readonly dialogService = inject(DialogService);
  private readonly resourceActions = inject(ResourceActionsService);
  private readonly resourceCreationDialog = inject(ResourceCreationDialogService);
  private readonly toastService = inject(ToastService);
  private readonly currentUserStore = inject(CurrentUserStore);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);
  private readonly state = signal<ResourceDetailState>({ kind: 'idle' });
  private readonly loadCommands = new Subject<LoadCommand>();
  private readonly historyOpenState = signal(false);
  private readonly historyLoadingState = signal(false);
  private readonly historyItemsState = signal<ResourceVersionSummary[]>([]);
  private readonly historyErrorState = signal('');
  private readonly selectedVersionIdsState = signal<readonly string[]>([]);
  private readonly selectedDistributionResourceIdState = signal<string | null>(null);
  private readonly selectedDistributionState = signal<DatasetDistributionForm | null>(null);
  private readonly saveFailedState = signal(false);
  private historySubscription: Subscription | null = null;
  private loadGeneration = 0;

  readonly loading = computed(() => this.state().kind === 'loading');
  readonly context = computed(() => {
    const state = this.state();
    return state.kind === 'idle' ? null : state.context;
  });
  readonly loadError = computed(() => {
    const state = this.state();
    return state.kind === 'error' ? state.message : '';
  });
  readonly datasetVersion = computed(() => {
    const state = this.state();
    return state.kind === 'loaded-dataset' ? state.version : null;
  });
  readonly resourceVersion = computed(() => {
    const state = this.state();
    return state.kind === 'loaded-software' ? state.version : null;
  });
  readonly rejectionAuthorName = computed(() => {
    const state = this.state();
    return state.kind === 'loaded-dataset' || state.kind === 'loaded-software'
      ? state.rejectionAuthorName
      : null;
  });
  readonly datasetForm = computed(() => {
    const state = this.state();
    return state.kind === 'loaded-dataset' ? state.form : null;
  });
  readonly softwareApplicationForm = computed(() => {
    const state = this.state();
    return state.kind === 'loaded-software' ? state.applicationForm : null;
  });
  readonly softwareSourceCodeForm = computed(() => {
    const state = this.state();
    return state.kind === 'loaded-software' ? state.sourceCodeForm : null;
  });
  readonly status = computed<VersioningStatus | null>(() =>
    this.datasetVersion()?.status ?? this.resourceVersion()?.status ?? null
  );
  readonly name = computed(() => {
    const metadata = (this.datasetVersion() ?? this.resourceVersion())?.metadata as
      | { title?: string; name?: string }
      | undefined;
    return metadata?.title ?? metadata?.name ?? 'Resource detail';
  });
  readonly title = computed(() =>
    this.datasetForm()?.title ||
    this.softwareApplicationForm()?.name ||
    this.softwareSourceCodeForm()?.name ||
    this.name()
  );
  readonly description = computed(() => {
    const metadata = (this.datasetVersion() ?? this.resourceVersion())?.metadata as
      | { description?: string }
      | undefined;
    return metadata?.description ?? 'No description available.';
  });
  readonly keywords = computed(() => {
    const keywords = (this.datasetVersion() ?? this.resourceVersion())?.metadata.keywords;
    return keywords ? [...keywords] : [];
  });
  readonly distributionCount = computed(() => {
    const metadata = (this.datasetVersion() ?? this.resourceVersion())?.metadata as
      | { distributions?: unknown[] }
      | undefined;
    return metadata?.distributions?.length ?? 0;
  });
  readonly navigationItems = computed(() => {
    const resourceType = this.context()?.resourceType;
    return resourceType ? resourceDetailNavigationItems(resourceType) : [];
  });
  readonly rootLabel = computed(() => {
    const resourceType = this.context()?.resourceType;
    return resourceType ? resourceDetailRootLabel(resourceType) : 'Data';
  });
  readonly groupPermissions = computed(() => {
    const version = this.datasetVersion() ?? this.resourceVersion();
    const groupId = version?.group_id ?? this.context()?.groupId ?? '';
    return this.currentUserStore.groupPermissions(groupId);
  });
  readonly belongsToResourceGroup = computed(() => {
    const version = this.datasetVersion() ?? this.resourceVersion();
    const groupId = version?.group_id ?? this.context()?.groupId ?? '';
    return this.currentUserStore.belongsToGroup(groupId).status === 'ACTIVE';
  });
  readonly userCanViewHistory = computed(() =>
    this.belongsToResourceGroup()
      || this.currentUserStore.isAdmin()
      || this.currentUserStore.hasGlobalPermission('global.resource.read')
  );
  readonly capabilities = computed(() => resourceCapabilities(
    this.status(),
    this.groupPermissions(),
    this.resourceCreationDialog.groups().length > 0,
    this.userCanViewHistory()
  ));
  readonly canEdit = computed(() => this.capabilities().edit && !this.resourceActions.saving());
  readonly canDelete = computed(() => this.capabilities().delete && Boolean(this.versionContext()));
  readonly canCopy = computed(() => this.capabilities().copy && Boolean(this.versionContext()));
  readonly canViewHistory = computed(() => this.capabilities().viewHistory);
  readonly historyOpen = this.historyOpenState.asReadonly();
  readonly historyLoading = this.historyLoadingState.asReadonly();
  readonly historyItems = this.historyItemsState.asReadonly();
  readonly historyError = this.historyErrorState.asReadonly();
  readonly selectedVersionIds = this.selectedVersionIdsState.asReadonly();
  readonly selectedDistributionResourceId = this.selectedDistributionResourceIdState.asReadonly();
  readonly canCompareVersions = computed(() => this.selectedVersionIds().length === 2);
  readonly sidebarActions = computed<ResourceActionItem[]>(() => {
    const context = this.context();
    if (!context) return [];

    const actions = this.resourceActions.sidebarActions(this.status(), this.groupPermissions());
    return this.saveFailedState()
      ? actions.map((action) => action.key === 'submit'
          ? {
              ...action,
              disabled: true,
              disabledReason: 'Submit will be available after the next successful save.'
            }
          : action)
      : actions;
  });
  readonly temporalWarningKind = computed(() => {
    const form = this.datasetForm();
    return form ? temporalWarningKind(form) : 'none';
  });
  readonly temporalWarningMessage = computed(() => {
    const form = this.datasetForm();
    return form ? temporalWarningMessage(form) : '';
  });
  readonly createdUpdatedWarningKind = computed(() => {
    const form = this.datasetForm();
    return form ? createdUpdatedWarningKind(form) : 'none';
  });
  readonly createdUpdatedWarningMessage = computed(() => {
    const form = this.datasetForm();
    return form ? createdUpdatedWarningMessage(form) : '';
  });

  readonly actionError = this.resourceActions.error;
  readonly saving = this.resourceActions.saving;
  readonly withdrawing = this.resourceActions.withdrawing;
  readonly publishing = this.resourceActions.publishing;
  readonly creatingDraft = this.resourceActions.creatingDraft;
  readonly archiving = this.resourceActions.archiving;
  readonly rejecting = this.resourceActions.rejecting;
  readonly reopening = this.resourceActions.reopening;
  readonly deleting = this.resourceActions.deleting;
  constructor() {
    this.loadCommands
      .pipe(
        switchMap((command) => {
          if (command.kind === 'clear') {
            this.state.set({ kind: 'idle' });
            return EMPTY;
          }

          const context = command.context;
          this.state.set({ kind: 'loading', context });
          return this.apiService.getResourceVersion(context.resourceType, context.resourceId, context.versionId).pipe(
            switchMap((version) => {
              if (!version.rejected_by) {
                return of(this.loadedState(context, version));
              }

              return this.apiService.getUser(version.rejected_by).pipe(
                map((user) => {
                  const name = `${user.given_name} ${user.family_name}`.trim();
                  return this.loadedState(context, version, name || user.email || version.rejected_by);
                }),
                catchError((error) => {
                  console.error('Failed to resolve rejection author', error);
                  return of(this.loadedState(context, version, version.rejected_by));
                })
              );
            }),
            catchError((error) => {
              console.error(`Failed to load ${context.resourceType} resource version`, error);
              return of({
                kind: 'error',
                context,
                message: 'Failed to load resource version.'
              } satisfies ResourceDetailState);
            })
          );
        }),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe((state) => this.state.set(state));
  }

  load(context: ResourceDetailRouteContext): void {
    this.loadGeneration += 1;
    this.selectedDistributionResourceIdState.set(null);
    this.selectedDistributionState.set(null);
    this.closeVersionHistory();
    this.saveFailedState.set(false);
    this.resourceActions.clearError();
    this.dialogService.dismiss();
    this.loadCommands.next({ kind: 'load', context });
  }

  clear(): void {
    this.loadGeneration += 1;
    this.selectedDistributionResourceIdState.set(null);
    this.selectedDistributionState.set(null);
    this.closeVersionHistory();
    this.saveFailedState.set(false);
    this.resourceActions.clearError();
    this.dialogService.dismiss();
    this.loadCommands.next({ kind: 'clear' });
  }

  openVersionHistory(): void {
    const context = this.context();
    const version = this.datasetVersion() ?? this.resourceVersion();
    if (!this.canViewHistory() || !context || !version) {
      return;
    }

    this.historySubscription?.unsubscribe();
    this.toastService.dismiss();
    this.historyOpenState.set(true);
    this.historyLoadingState.set(true);
    this.historyItemsState.set([]);
    this.historyErrorState.set('');
    this.selectedVersionIdsState.set([]);

    this.historySubscription = this.apiService
      .listResourceVersions(context.resourceType, version.resource_id)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (items) => {
          this.historyItemsState.set(
            [...items].sort((left, right) => Date.parse(right.updated_at) - Date.parse(left.updated_at))
          );
          this.historyLoadingState.set(false);
        },
        error: (error) => {
          console.error('Failed to load resource version history', error);
          this.historyItemsState.set([]);
          this.historyErrorState.set('Failed to load version history.');
          this.historyLoadingState.set(false);
        }
      });
  }

  closeVersionHistory(): void {
    this.historySubscription?.unsubscribe();
    this.historySubscription = null;
    this.historyOpenState.set(false);
    this.historyLoadingState.set(false);
    this.historyItemsState.set([]);
    this.historyErrorState.set('');
    this.selectedVersionIdsState.set([]);
  }

  toggleVersionSelection(versionId: string): void {
    if (!this.canViewHistory()) {
      return;
    }

    const selectedIds = this.selectedVersionIds();
    if (selectedIds.includes(versionId)) {
      this.selectedVersionIdsState.set(selectedIds.filter((id) => id !== versionId));
    } else if (selectedIds.length < 2) {
      this.selectedVersionIdsState.set([...selectedIds, versionId]);
    }
  }

  isVersionSelected(versionId: string): boolean {
    return this.selectedVersionIds().includes(versionId);
  }

  isVersionSelectionDisabled(versionId: string): boolean {
    return !this.isVersionSelected(versionId) && this.selectedVersionIds().length >= 2;
  }

  viewVersion(versionId: string): void {
    const context = this.context();
    const version = this.versionContext();
    if (!this.canViewHistory() || !context || !version || !this.historyItems().some((item) => item.id === versionId)) {
      return;
    }

    this.closeVersionHistory();
    if (versionId === version.versionId) {
      return;
    }

    void this.router.navigate(['/', context.sectionPath, version.resourceId, versionId], {
      queryParams: {
        groupId: version.groupId,
        dataType: version.resourceType,
        returnUrl: context.returnUrl
      }
    });
  }

  compareSelectedVersions(): void {
    const [firstVersionId, secondVersionId] = this.selectedVersionIds();
    const context = this.context();
    const version = this.datasetVersion() ?? this.resourceVersion();
    if (!this.canViewHistory() || !firstVersionId || !secondVersionId || !context || !version) {
      return;
    }

    const firstVersion = this.historyItems().find((item) => item.id === firstVersionId);
    const secondVersion = this.historyItems().find((item) => item.id === secondVersionId);
    const [leftVersionId, rightVersionId] = firstVersion && secondVersion
      ? orderVersionsByCreatedAt(firstVersion, secondVersion).map((item) => item.id)
      : [firstVersionId, secondVersionId];

    void this.router.navigate(['/', context.sectionPath, version.resource_id, 'compare'], {
      queryParams: {
        leftVersionId,
        rightVersionId,
        sourceVersionId: version.id,
        groupId: version.group_id,
        dataType: context.resourceType,
        returnUrl: context.returnUrl
      }
    });
    this.closeVersionHistory();
  }

  setDatasetForm(form: DatasetDetailForm): void {
    const state = this.state();
    if (state.kind === 'loaded-dataset') {
      this.state.set({ ...state, form: { ...form } });
    }
  }

  updateSoftwareApplicationForm(metadata: SoftwareApplicationResourceMetadata | SoftwareSourceCodeResourceMetadata): void {
    const state = this.state();
    if (state.kind === 'loaded-software' && metadata.resource_type === 'software-application') {
      this.state.set({ ...state, applicationForm: metadata, sourceCodeForm: null });
    }
  }

  updateSoftwareSourceCodeForm(metadata: SoftwareApplicationResourceMetadata | SoftwareSourceCodeResourceMetadata): void {
    const state = this.state();
    if (state.kind === 'loaded-software' && metadata.resource_type === 'software-source-code') {
      this.state.set({ ...state, applicationForm: null, sourceCodeForm: metadata });
    }
  }

  updateDatasetSpatial(spatial: DatasetSpatialForm | null): void {
    this.updateDatasetForm((form) => ({ ...form, spatial }));
  }

  updateDatasetTemporal(temporal: DatasetTemporalForm): void {
    this.updateDatasetForm((form) => ({ ...form, temporal }));
  }

  updateDatasetTemporalMode(temporalMode: 'calendar' | 'geological'): void {
    this.updateDatasetForm((form) => ({ ...form, temporalMode }));
  }

  updateDatasetGeologicalTemporal(geologicalTemporal: DatasetGeologicalTemporalForm): void {
    this.updateDatasetForm((form) => ({ ...form, geologicalTemporal }));
  }

  updateDatasetContactPoints(contactPoints: DatasetWebServiceContactPointForm[]): void {
    this.updateDatasetForm((form) => ({ ...form, contactPoints }));
  }

  updateDatasetProviders(providers: DatasetProviderForm[]): void {
    this.updateDatasetForm((form) => ({ ...form, providers }));
  }

  updateDatasetCategories(categories: DatasetCategoryForm[]): void {
    this.updateDatasetForm((form) => ({ ...form, categories }));
  }

  updateDatasetDistributions(distributions: DatasetDistributionForm[]): void {
    this.updateDatasetForm((form) => ({ ...form, distributions }));
  }

  selectDistribution(distribution: DatasetDistributionForm | null): void {
    this.selectedDistributionResourceIdState.set(distribution?.resourceId ?? null);
    this.selectedDistributionState.set(distribution);
  }

  buildSaveContext(): SaveResourceContext | null {
    const targetStatus = this.status()?.toLowerCase() === 'submitted' ? 'submitted' : 'draft';
    const datasetVersion = this.datasetVersion();
    const datasetForm = this.datasetForm();

    if (datasetVersion && datasetForm) {
      return {
        resourceType: 'dataset',
        resourceId: datasetVersion.resource_id,
        versionId: datasetVersion.id,
        targetStatus,
        payload: toDatasetSaveRequest(datasetForm, datasetVersion.revision, datasetVersion.metadata)
      };
    }

    const resourceVersion = this.resourceVersion();
    const applicationForm = this.softwareApplicationForm();
    if (resourceVersion && applicationForm) {
      return {
        resourceType: 'software-application',
        resourceId: resourceVersion.resource_id,
        versionId: resourceVersion.id,
        targetStatus,
        payload: toSoftwareApplicationSaveRequest(applicationForm, resourceVersion.revision)
      };
    }

    const sourceCodeForm = this.softwareSourceCodeForm();
    if (resourceVersion && sourceCodeForm) {
      return {
        resourceType: 'software-source-code',
        resourceId: resourceVersion.resource_id,
        versionId: resourceVersion.id,
        targetStatus,
        payload: toSoftwareSourceCodeSaveRequest(sourceCodeForm, resourceVersion.revision)
      };
    }

    return null;
  }

  handleSidebarAction(actionKey: ResourceActionKey): void {
    switch (actionKey) {
      case 'save':
        this.save();
        break;
      case 'submit':
        this.submit();
        break;
      case 'withdraw':
        this.withdraw();
        break;
      case 'publish':
        this.publish();
        break;
      case 'create-new-draft':
        this.createDraft();
        break;
      case 'archive':
        this.archive();
        break;
      case 'reject':
        void this.openRejectDialog();
        break;
      case 'revert-to-draft':
        this.reopen();
        break;
      case 'delete':
        void this.openDeleteDialog();
        break;
    }
  }

  save(): void {
    if (this.saving() || !this.canEdit()) {
      return;
    }

    if (!this.validateBeforeSave()) {
      return;
    }
    const saveContext = this.buildSaveContext();
    if (!saveContext) {
      return;
    }

    const saveGeneration = this.loadGeneration;
    this.resourceActions.save(saveContext).pipe(takeUntilDestroyed(this.destroyRef)).subscribe((savedVersion) => {
      // Ignore responses belonging to an earlier loaded instance, even at the same route.
      const currentContext = this.context();
      if (
        saveGeneration !== this.loadGeneration
        || !currentContext
        || currentContext.resourceType !== saveContext.resourceType
        || currentContext.resourceId !== saveContext.resourceId
        || currentContext.versionId !== saveContext.versionId
      ) {
        return;
      }

      if (savedVersion) {
        this.saveFailedState.set(false);
        this.applySavedVersion(saveContext.resourceType, savedVersion);
      } else {
        this.saveFailedState.set(true);
      }
    });
  }

  private saveValidationIssues() {
    const datasetForm = this.datasetForm();
    if (datasetForm) {
      return [
        ...datasetDateValidationIssues(datasetForm),
        ...datasetParameterDefaultValidationIssues(datasetForm),
        ...datasetRequiredFieldValidationIssues(datasetForm),
        ...datasetUrlValidationIssues(datasetForm),
        ...identifierPairValidationIssues(datasetForm.persistentIdentifiers, 'persistent_identifiers')
      ];
    }

    const applicationForm = this.softwareApplicationForm();
    if (applicationForm) {
      return [
        ...softwareRequiredFieldValidationIssues(applicationForm),
        ...softwareApplicationUrlValidationIssues(applicationForm),
        ...identifierPairValidationIssues(applicationForm.identifiers, 'identifiers')
      ];
    }

    const sourceCodeForm = this.softwareSourceCodeForm();
    return sourceCodeForm
      ? [
          ...softwareRequiredFieldValidationIssues(sourceCodeForm),
          ...softwareSourceCodeUrlValidationIssues(sourceCodeForm),
          ...identifierPairValidationIssues(sourceCodeForm.identifiers, 'identifiers')
        ]
      : [];
  }

  private validateBeforeSave(): boolean {
    this.resourceActions.clearError();
    const validationIssues = this.saveValidationIssues();
    if (!validationIssues.length) {
      return true;
    }

    this.saveFailedState.set(true);
    this.resourceActions.setValidationError('Fix invalid fields before saving.', validationIssues);
    return false;
  }

  submit(): void {
    if (this.saving() || this.deleting() || this.saveFailedState() || !this.capabilities().submit) {
      return;
    }
    if (!this.capabilities().edit) {
      this.runAndReload((context) => this.resourceActions.submit(context, this.title()));
      return;
    }

    if (!this.validateBeforeSave()) {
      return;
    }
    const saveContext = this.buildSaveContext();
    const routeContext = this.context();
    if (!saveContext || !routeContext) {
      return;
    }

    const saveGeneration = this.loadGeneration;
    this.resourceActions.saveAndSubmit(saveContext, this.title())
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((outcome) => {
        const currentContext = this.context();
        if (
          saveGeneration !== this.loadGeneration
          || !currentContext
          || currentContext.resourceType !== saveContext.resourceType
          || currentContext.resourceId !== saveContext.resourceId
          || currentContext.versionId !== saveContext.versionId
        ) {
          return;
        }

        if (!outcome) {
          return;
        }
        if (!outcome.savedVersion) {
          this.saveFailedState.set(true);
          return;
        }

        this.saveFailedState.set(false);
        this.applySavedVersion(saveContext.resourceType, outcome.savedVersion);
        if (outcome.submitResult) {
          this.loadCommands.next({ kind: 'load', context: routeContext });
        }
      });
  }

  withdraw(): void {
    if (this.withdrawing() || !this.capabilities().withdraw) {
      return;
    }
    this.runAndReload((context) => this.resourceActions.withdraw(context, this.title()));
  }

  publish(): void {
    if (this.publishing() || this.rejecting() || !this.capabilities().publish) {
      return;
    }
    this.runAndReload((context) => this.resourceActions.publish(context, this.title()));
  }

  archive(): void {
    if (this.archiving() || this.creatingDraft() || !this.capabilities().archive) {
      return;
    }
    this.runAndReload((context) => this.resourceActions.archive(context, this.title()));
  }

  copy(): void {
    if (!this.capabilities().copy) return;

    const versionContext = this.versionContext();
    const routeContext = this.context();
    if (!versionContext || !routeContext) return;

    this.resourceCreationDialog.openCopy(
      versionContext.resourceType,
      versionContext.resourceId,
      versionContext.groupId,
      routeContext.sectionPath
    );
  }

  reopen(): void {
    if (this.reopening() || !this.capabilities().reopen) {
      return;
    }
    this.runAndReload((context) => this.resourceActions.reopen(context, this.title()));
  }

  async openRejectDialog(): Promise<void> {
    if (this.rejecting() || !this.capabilities().reject) {
      return;
    }

    this.resourceActions.clearError();
    const note = await this.dialogService.prompt({
      eyebrow: 'Reject Resource',
      title: 'Reject this submission?',
      message: 'Add a reviewer note before rejecting.',
      inputLabel: 'Note',
      placeholder: 'Enter rejection note',
      confirmLabel: 'Reject',
      destructive: true,
      required: true
    });
    if (note) {
      this.reject(note);
    }
  }

  reject(note: string): void {
    if (this.rejecting() || !this.capabilities().reject) {
      return;
    }
    this.runAndReload((context) => this.resourceActions.reject(context, note, this.title()));
  }

  createDraft(): void {
    const status = this.status();
    if (
      this.creatingDraft() ||
      this.archiving() ||
      !this.capabilities().createDraft ||
      (status !== 'PUBLISHED' && status !== 'ARCHIVED')
    ) {
      return;
    }

    const versionContext = this.versionContext();
    const routeContext = this.context();
    if (!versionContext || !routeContext) {
      return;
    }

    this.resourceActions
      .createDraft(versionContext, status, routeContext.sectionPath)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((route) => {
        if (!route) {
          if (!this.actionError()) {
            this.resourceActions.setError('Draft created, but its detail page could not be opened.');
          }
          return;
        }
        void this.router.navigate(route, {
          queryParams: { groupId: versionContext.groupId, dataType: routeContext.resourceType }
        });
      });
  }

  async openDeleteDialog(): Promise<void> {
    if (this.deleting() || !this.canDelete()) {
      return;
    }

    this.resourceActions.clearError();
    this.toastService.dismiss();
    const confirmed = await this.dialogService.confirm({
      eyebrow: 'Confirm Delete',
      title: 'Delete this draft?',
      message: 'You are about to permanently delete the current draft version. This action cannot be undone.',
      confirmLabel: 'Delete draft',
      destructive: true
    });
    if (confirmed) {
      this.delete();
    }
  }

  delete(): void {
    if (this.deleting() || !this.canDelete()) {
      return;
    }

    const versionContext = this.versionContext();
    const routeContext = this.context();
    if (!versionContext || !routeContext) {
      return;
    }

    this.resourceActions.delete(versionContext).pipe(takeUntilDestroyed(this.destroyRef)).subscribe((result) => {
      if (!result && this.actionError()) {
        return;
      }
      void this.router.navigate(['/', routeContext.sectionPath], {
        replaceUrl: true,
        queryParams: routeContext.groupId ? { groupId: routeContext.groupId } : undefined
      });
    });
  }

  private loadedState(
    context: ResourceDetailRouteContext,
    version: ResourceVersionResponse<DiscoveryResourceType>,
    rejectionAuthorName: string | null = null
  ): LoadedDatasetState | LoadedSoftwareState {
    if (context.resourceType === 'dataset') {
      const datasetVersion = version as ResourceVersionResponse<'dataset'>;
      return {
        kind: 'loaded-dataset',
        context,
        version: datasetVersion,
        form: toDatasetDetailForm(datasetVersion.metadata),
        rejectionAuthorName
      };
    }

    const softwareVersion = version as SoftwareResourceVersion;
    if (context.resourceType === 'software-application') {
      return {
        kind: 'loaded-software',
        context,
        version: softwareVersion,
        applicationForm: structuredClone(version.metadata as SoftwareApplicationResourceMetadata),
        sourceCodeForm: null,
        rejectionAuthorName
      };
    }

    return {
      kind: 'loaded-software',
      context,
      version: softwareVersion,
      applicationForm: null,
      sourceCodeForm: structuredClone(version.metadata as SoftwareSourceCodeResourceMetadata),
      rejectionAuthorName
    };
  }

  private updateDatasetForm(update: (form: DatasetDetailForm) => DatasetDetailForm): void {
    const state = this.state();
    if (state.kind === 'loaded-dataset') {
      this.state.set({ ...state, form: update(state.form) });
    }
  }

  private versionContext(): ResourceVersionContext | null {
    const routeContext = this.context();
    const version = this.datasetVersion() ?? this.resourceVersion();
    if (!routeContext || !version) {
      return null;
    }

    return {
      resourceType: routeContext.resourceType,
      resourceId: version.resource_id,
      versionId: version.id,
      groupId: version.group_id
    };
  }

  private runAndReload(
    action: (context: ResourceVersionContext) => ReturnType<ResourceActionsService['submit']>
  ): void {
    const versionContext = this.versionContext();
    const routeContext = this.context();
    if (!versionContext || !routeContext) {
      return;
    }

    action(versionContext).pipe(takeUntilDestroyed(this.destroyRef)).subscribe((result) => {
      if (result) {
        this.loadCommands.next({ kind: 'load', context: routeContext });
      }
    });
  }

  private applySavedVersion(resourceType: DiscoveryResourceType, savedVersion: ResourceVersion): void {
    const context = this.context();
    if (!context) {
      return;
    }

    const nextState = this.loadedState(
      { ...context, resourceType },
      savedVersion as ResourceVersionResponse<DiscoveryResourceType>
    );
    if (nextState.kind === 'loaded-dataset') {
      const selectedResourceId = this.selectedDistributionResourceIdState();
      const selectedDistributionDraft = this.selectedDistributionState();
      const selectedFingerprint = selectedDistributionDraft
        ? distributionSelectionFingerprint(selectedDistributionDraft)
        : null;
      const selectedByResourceId = selectedResourceId
        ? nextState.form.distributions.find((distribution) => distribution.resourceId === selectedResourceId)
        : undefined;
      const fingerprintMatches = !selectedByResourceId && selectedFingerprint
        ? nextState.form.distributions.filter(
            (distribution) => distributionSelectionFingerprint(distribution) === selectedFingerprint
          )
        : [];
      const selectedDistribution = selectedByResourceId ?? (fingerprintMatches.length === 1 ? fingerprintMatches[0] : undefined);
      this.selectedDistributionResourceIdState.set(selectedDistribution?.resourceId ?? null);
      this.selectedDistributionState.set(selectedDistribution ?? null);
    }
    this.state.set(nextState);
  }
}

function distributionSelectionFingerprint(distribution: DatasetDistributionForm): string {
  let endpoint: string;
  if (distribution.kind === 'downloadable-file') {
    endpoint = `${distribution.downloadableFile.url}\u0000${distribution.downloadableFile.format}`;
  } else {
    const configuration = distribution.webService.configuration;
    switch (configuration.type) {
      case 'HTTP':
      case 'DYNAMIC':
        endpoint = configuration.templateUrl;
        break;
      case 'WFS':
        endpoint = configuration.getFeatureTemplateUrl;
        break;
      case 'WMS':
      case 'WMTS':
        endpoint = configuration.capabilitiesUrl;
        break;
    }
  }

  return JSON.stringify({
    kind: distribution.kind,
    type: distribution.type,
    title: distribution.title.trim(),
    description: distribution.description.trim(),
    endpoint: endpoint.trim(),
  });
}

function identifierPairValidationIssues(
  identifiers: readonly { type: string; value: string }[],
  targetField: 'persistent_identifiers' | 'identifiers'
): FormValidationIssue[] {
  return identifiers.flatMap((identifier, index) => {
    const hasType = Boolean(identifier.type.trim());
    const hasValue = Boolean(identifier.value.trim());
    if (hasType && hasValue) {
      return [];
    }

    const missingField = hasType ? 'value' : 'type';
    return [{
      label: `Persistent identifier ${index + 1}`,
      message: `Persistent identifier ${index + 1} requires both type and value.`,
      target: `metadata.${targetField}.${index}.${missingField}`
    }];
  });
}
