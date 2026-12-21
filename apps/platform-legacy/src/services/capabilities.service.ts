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
  policies?: PolicySettings | { enabled: false };
  main_menu?: MenuItem[];
}
/* eslint-enable @typescript-eslint/naming-convention */

@Injectable({ providedIn: 'root' })
export class CapabilitiesService {
  public readonly capabilities$ = this.http.get<Capabilities>('api/v1/capabilities').pipe(
    tap(({ branding }) => {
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
  private branding: Capabilities['branding'];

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
}
