// See storage-alerts.md.
import { Component, inject } from '@angular/core';
import { STORAGE_FAILURE, StorageStatus, type StorageFailure } from '../storage';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from './alert';

/** The words for each failed write, which say what to do. */
const FAILURE_KEY: Readonly<Record<StorageFailure, string>> = {
  [STORAGE_FAILURE.Quota]: 'app.storage_quota',
  [STORAGE_FAILURE.Unavailable]: 'app.storage_unavailable',
  [STORAGE_FAILURE.Aborted]: 'app.storage_aborted',
};

@Component({
  imports: [Alert, TranslatePipe],
  selector: 'rw-storage-alerts',
  styleUrl: './storage-alerts.css',
  templateUrl: './storage-alerts.html',
})
export class StorageAlerts {
  readonly status = inject(StorageStatus);

  failureKey(failure: StorageFailure): string {
    return FAILURE_KEY[failure];
  }
}
