import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting, HttpTestingController } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import type { Capabilities } from '../../generated/backofficeSchemas';
import { CapabilitiesService } from './capabilities.service';

describe('CapabilitiesService branding', () => {
  let favicon: HTMLLinkElement;

  beforeEach(() => {
    favicon = document.querySelector<HTMLLinkElement>('link[rel~="icon"]') ?? document.createElement('link');
    favicon.rel = 'icon';
    favicon.type = 'image/x-icon';
    favicon.href = 'OSS_Logos/favicon.ico';
    if (!favicon.isConnected) document.head.appendChild(favicon);

    TestBed.configureTestingModule({
      providers: [CapabilitiesService, provideHttpClient(), provideHttpClientTesting()]
    });
  });

  it('uses bundled branding when the capability is absent', async () => {
    const service = TestBed.inject(CapabilitiesService);
    const initialization = service.initialize();
    TestBed.inject(HttpTestingController).expectOne('api/v1/capabilities').flush(capabilities());
    await initialization;

    expect(service.logoUrl()).toBe('OSS_Logos/logo-opensource-1-light.png');
    expect(service.logoLightUrl()).toBe('OSS_Logos/logo-opensource-1-dark.png');
    expect(favicon.getAttribute('href')).toBe('OSS_Logos/favicon.ico');
  });

  it('uses Gateway branding URLs and removes a failed remote favicon', async () => {
    const service = TestBed.inject(CapabilitiesService);
    const initialization = service.initialize();
    TestBed.inject(HttpTestingController).expectOne('api/v1/capabilities').flush(capabilities({
      logo_url: 'https://branding.example.org/logo.svg',
      logo_light_url: 'https://branding.example.org/logo-light.svg',
      favicon_url: 'https://branding.example.org/favicon.svg'
    }));
    await initialization;

    expect(service.logoUrl()).toBe('https://branding.example.org/logo.svg');
    expect(service.logoLightUrl()).toBe('https://branding.example.org/logo-light.svg');
    expect(favicon.getAttribute('href')).toBe('https://branding.example.org/favicon.svg');
    expect(favicon.hasAttribute('type')).toBe(false);

    favicon.dispatchEvent(new Event('error'));
    expect(favicon.hasAttribute('href')).toBe(false);
  });
});

function capabilities(branding?: NonNullable<Capabilities['branding']>): Capabilities {
  return {
    authentication: { root_url: 'https://auth.example.org' },
    notifications: { email_enabled: true },
    metadata_sync: { management: 'local' },
    policies: { enabled: false },
    ...(branding ? { branding } : {})
  };
}
