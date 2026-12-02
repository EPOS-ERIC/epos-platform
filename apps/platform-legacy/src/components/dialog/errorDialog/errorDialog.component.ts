import { Component, OnInit } from '@angular/core';
import { environment } from 'environments/environment';
import { CapabilitiesService } from 'services/capabilities.service';

@Component({
  selector: 'app-error-dialog',
  templateUrl: './errorDialog.component.html',
  styleUrls: ['./errorDialog.component.scss']
})
export class ErrorDialogComponent implements OnInit {
  public environment = environment;

  constructor(public readonly capabilities: CapabilitiesService) { }

  ngOnInit() {
    console.log();
  }
}
