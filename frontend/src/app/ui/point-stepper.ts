// See point-stepper.md.
import { Component, input, output } from '@angular/core';

@Component({
  selector: 'rw-point-stepper',
  styleUrl: './point-stepper.css',
  templateUrl: './point-stepper.html',
})
export class PointStepper {
  readonly label = input.required<string>();
  readonly value = input.required<number>();
  readonly canAdd = input(true);
  readonly canRemove = input(true);
  readonly add = output<void>();
  readonly remove = output<void>();
}
