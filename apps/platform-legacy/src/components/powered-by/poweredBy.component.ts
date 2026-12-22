import { Component, Input } from '@angular/core';

@Component({
  selector: 'app-powered-by',
  templateUrl: 'poweredBy.component.html',
  styleUrls: ['poweredBy.component.scss'],
})
export class PoweredByComponent {

  @Input() text!: string;
  @Input() url!: string;

}
