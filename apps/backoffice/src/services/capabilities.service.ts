import { HttpClient } from '@angular/common/http';
import { DOCUMENT } from '@angular/common';
import { computed, inject, Injectable, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';

import type { Capabilities } from '../../generated/backofficeSchemas';

@Injectable({ providedIn: 'root' })
export class CapabilitiesService {
  private readonly http = inject(HttpClient);
  private readonly document = inject(DOCUMENT);
  private initialization?: Promise<Capabilities>;

  readonly capabilities = signal<Capabilities | null>(null);
  readonly emailNotificationsEnabled = computed(() => this.capabilities()?.notifications.email_enabled ?? false);
  readonly metadataSyncManagement = computed(() => this.capabilities()?.metadata_sync.management ?? null);
  readonly metadataSyncBaseUrl = computed(() => this.capabilities()?.metadata_sync.base_url ?? null);
  readonly issueTracker = computed(() => this.capabilities()?.issue_tracker ?? null);
  readonly branding = computed(() => this.capabilities()?.branding ?? null);
  readonly logoUrl = computed(() => this.branding()?.logo_url ?? 'OSS_Logos/logo-opensource-1-light.png');
  readonly logoLightUrl = computed(() => {
    const branding = this.branding();
    return branding ? (branding.logo_light_url ?? branding.logo_url) : 'OSS_Logos/logo-opensource-1-dark.png';
  });

  initialize(): Promise<Capabilities> {
    this.initialization ??= firstValueFrom(this.http.get<Capabilities>('api/v1/capabilities'))
      .then((capabilities) => {
        this.capabilities.set(capabilities);
        this.applyFavicon(capabilities);
        return capabilities;
      });
    return this.initialization;
  }

  private applyFavicon(capabilities: Capabilities): void {
    const favicon = this.document.querySelector<HTMLLinkElement>('link[rel~="icon"]');
    if (!favicon) return;

    const branding = capabilities.branding;
    if (!branding) {
      favicon.type = 'image/x-icon';
      favicon.href = 'OSS_Logos/favicon.ico';
      return;
    }

    favicon.removeAttribute('type');
    favicon.href = branding.favicon_url ?? branding.logo_url;
    favicon.addEventListener('error', () => favicon.removeAttribute('href'), { once: true });
  }
}
