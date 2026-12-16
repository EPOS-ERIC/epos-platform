import { Component, EventEmitter, Input, OnInit, Output, OnDestroy } from '@angular/core';
import { NotificationService } from './notification.service';
import { LocalStoragePersister } from 'services/model/persisters/localStoragePersister';
import { TourService } from 'services/tour.service';
import { catchError, map, of, Subscription } from 'rxjs';
import { CapabilitiesService } from 'services/capabilities.service';
import { NotificationMessage } from 'services/notification.service';
import { Clipboard } from '@angular/cdk/clipboard';
import { MatSnackBar } from '@angular/material/snack-bar';


@Component({
  selector: 'app-notification',
  templateUrl: './notification.component.html',
  styleUrls: ['./notification.component.scss'],
})
export class NotificationComponent implements OnInit, OnDestroy {

  @Input() showMessage = true;
  @Input() type = NotificationService.TYPE_INFO;
  @Input() id = '';
  @Input() checkShowAgain = false;
  @Input() title = '';
  @Input() message = '';
  @Input() httpError?: NotificationMessage['httpError'];

  @Output() showMessageEvent = new EventEmitter<boolean>();

  public icon = 'info';
  public readonly issueUrl$ = this.capabilities.capabilities$.pipe(
    map(capabilities => capabilities.issue_tracker?.open_new),
    catchError(() => of(undefined)),
  );
  private readonly subscriptions: Array<Subscription> = new Array<Subscription>();

  constructor(
    private readonly localStoragePersister: LocalStoragePersister,
    private readonly tourService: TourService,
    private readonly capabilities: CapabilitiesService,
    private readonly clipboard: Clipboard,
    private readonly snackBar: MatSnackBar,
    private readonly notificationService: NotificationService,
  ) {
  }
  ngOnInit(): void {
    switch (this.type) {
      case NotificationService.TYPE_INFO:
        this.icon = 'info';
        break;
      case NotificationService.TYPE_WARNING:
        this.icon = 'warning';
        break;
      case NotificationService.TYPE_ERROR:
        this.icon = 'error';
        break;
    }
    this.subscriptions.push(
    this.tourService.handleCloseNotificationObservable.subscribe(() => {
      this.showMessage = false;
  })
);
  }

  ngOnDestroy() {
    this.subscriptions.forEach(s => {
      s.unsubscribe();
    });
  }

  public handleShowAgain(checked: boolean): void {
    if (this.checkShowAgain) {
      if (checked) {
        // Don't show again
        this.localStoragePersister.set(this.id, false);
      } else {
        // Keep showing
        this.localStoragePersister.set(this.id, true);
      }
    }
  }

  public handleClose(): void {
    this.showMessage = false;
    this.showMessageEvent.emit(false);
  }

  public copyErrorDetails(error: NonNullable<NotificationMessage['httpError']>): void {
    const text = error.requestUrl === undefined ? error.details :
      `Request URL: ${error.requestUrl ?? 'Unavailable'}\nResponse status: ${error.status}\n\nBody:\n${error.details}`;
    const copied = this.clipboard.copy(text);
    this.snackBar.open(copied ? 'Error details copied' : 'Could not copy error details', 'Dismiss', { duration: 3000 });
  }

  public copyRequestUrl(url: string): void {
    const copied = this.clipboard.copy(url);
    this.notificationService.sendNotification(
      copied ? 'Request URL copied' : 'Could not copy the request URL',
      'x',
      copied ? NotificationService.TYPE_SUCCESS : NotificationService.TYPE_ERROR,
    );
  }

}
