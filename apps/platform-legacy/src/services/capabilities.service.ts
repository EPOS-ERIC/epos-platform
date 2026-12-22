import { DOCUMENT } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Inject, Injectable } from '@angular/core';
import { shareReplay, tap } from 'rxjs';
import type { MenuItem } from 'components/menu/menu.model';

interface PolicyDocument {
  url: string;
  description: string;
}

export interface PolicySettings {
  enabled: true;
  terms: PolicyDocument;
  privacy: PolicyDocument;
  cookies: PolicyDocument;
}

/* eslint-disable @typescript-eslint/naming-convention -- API response fields use snake_case. */
interface Capabilities {
  branding?: {
    logo_url: string;
    logo_light_url?: string;
    favicon_url?: string;
  };
  issue_tracker?: {
    open_new: string;
  };
  powered_by?: {
    text: string;
    url: string;
  };
  policies?: PolicySettings | { enabled: false };
  main_menu?: MenuItem[];
}
/* eslint-enable @typescript-eslint/naming-convention */

@Injectable({ providedIn: 'root' })
export class CapabilitiesService {
  public readonly capabilities$ = this.http.get<Capabilities>('api/v1/capabilities').pipe(
    tap(({ branding }) => {
      if (JSON.stringify(branding) !== JSON.stringify(this.branding)) {
        this.cacheBranding(branding);
      }
      this.branding = branding;
      if (branding) {
        const faviconUrl = branding.favicon_url ?? branding.logo_url;
        this.document.head.querySelectorAll<HTMLLinkElement>('link[rel="icon"], link[rel="shortcut icon"]').forEach(link => {
          link.href = faviconUrl;
          link.removeAttribute('type');
          link.removeAttribute('sizes');
        });
      }
    }),
    shareReplay(1),
  );
  private readonly brandingCacheKey = 'epos.platform.capabilities.branding';
  private branding = this.readCachedBranding();

  constructor(
    private readonly http: HttpClient,
    @Inject(DOCUMENT) private readonly document: Document,
  ) { }

  public get logoUrl(): string | undefined {
    return this.branding?.logo_url;
  }

  public get lightLogoUrl(): string | undefined {
    return this.branding?.logo_light_url ?? this.logoUrl;
  }

  private readCachedBranding(): Capabilities['branding'] {
    try {
      const cached = this.document.defaultView?.localStorage.getItem(this.brandingCacheKey);
      if (cached) {
        const branding = JSON.parse(cached) as Capabilities['branding'];
        if (typeof branding?.logo_url === 'string'
          && (branding.logo_light_url === undefined || typeof branding.logo_light_url === 'string')) {
          return branding;
        }
      }
    } catch {
      // Storage can be unavailable or contain invalid JSON.
    }
    return undefined;
  }

  private cacheBranding(branding: Capabilities['branding']): void {
    try {
      const storage = this.document.defaultView?.localStorage;
      if (branding) {
        storage?.setItem(this.brandingCacheKey, JSON.stringify(branding));
      } else {
        storage?.removeItem(this.brandingCacheKey);
      }
    } catch {
      // The fresh response still works when browser storage is unavailable or full.
    }
  }
}
