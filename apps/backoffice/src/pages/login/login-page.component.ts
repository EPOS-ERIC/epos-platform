import { Component, OnInit, inject, signal } from '@angular/core';
import { ActivatedRoute, Router } from '@angular/router';

import { AuthService } from '../../services/auth.service';
import { CapabilitiesService } from '../../services/capabilities.service';

@Component({
  selector: 'app-login-page',
  templateUrl: './login-page.component.html',
  styleUrl: './login-page.component.css'
})
export class LoginPageComponent implements OnInit {
  protected readonly authService = inject(AuthService);
  private readonly capabilitiesService = inject(CapabilitiesService);
  private readonly activatedRoute = inject(ActivatedRoute);
  private readonly router = inject(Router);
  protected readonly logoFailed = signal(false);
  protected readonly logoSrc = this.capabilitiesService.logoUrl;

  ngOnInit(): void {
    if (this.authService.authenticated()) {
      void this.router.navigateByUrl(this.authService.consumeReturnUrl());
    }
  }

  protected login(): void {
    this.authService.login(this.activatedRoute.snapshot.queryParamMap.get('returnUrl') ?? '/data');
  }
}
