/*
 * *****************************************************************************
 * Copyright (C) 2019-2022 Chrystian Huot <chrystian.huot@saubeo.solutions>
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>
 * ****************************************************************************
 */

import { ChangeDetectionStrategy, ChangeDetectorRef, Component, Input, OnDestroy, OnInit, QueryList, ViewChildren, ViewEncapsulation } from '@angular/core';
import { FormArray, FormControl, FormGroup } from '@angular/forms';
import { MatExpansionPanel } from '@angular/material/expansion';
import { AdminEvent, RdioScannerAdminService, Config } from '../admin.service';

/** The config sections the tab shell can point this host at. */
export type ConfigSection = 'options' | 'systems' | 'groupsTags' | 'patches' | 'access' | 'apiKeys' | 'dirWatch' | 'downstreams';

@Component({
    changeDetection: ChangeDetectionStrategy.OnPush,
    encapsulation: ViewEncapsulation.None,
    selector: 'rdio-scanner-admin-config',
    styleUrls: ['./config.component.scss'],
    templateUrl: './config.component.html',
})
export class RdioScannerAdminConfigComponent implements OnDestroy, OnInit {
    // Which section renders. The single instance (and so the single reactive
    // form with any unsaved edits) stays alive across section switches.
    @Input() section: ConfigSection = 'options';

    docker = false;

    form: FormGroup | undefined;

    get access(): FormArray {
        return this.form?.get('access') as FormArray;
    }

    get apiKeys(): FormArray {
        return this.form?.get('apiKeys') as FormArray;
    }

    get dirWatch(): FormArray {
        return this.form?.get('dirWatch') as FormArray;
    }

    get downstreams(): FormArray {
        return this.form?.get('downstreams') as FormArray;
    }

    get groups(): FormArray {
        return this.form?.get('groups') as FormArray;
    }

    get options(): FormGroup {
        return this.form?.get('options') as FormGroup;
    }

    get patches(): FormArray {
        return this.form?.get('patches') as FormArray;
    }

    get systems(): FormArray {
        return this.form?.get('systems') as FormArray;
    }

    get tags(): FormArray {
        return this.form?.get('tags') as FormArray;
    }

    // Read off config rather than mirrored into a field, so it tracks every
    // reassignment of this.config (login, config event, manual refresh)
    // without three separate assignments to keep in sync. Absent means an
    // older server that doesn't report it — assume ffmpeg is fine rather than
    // showing a warning we can't substantiate.
    get ffmpegAvailable(): boolean {
        return this.config?.ffmpegAvailable !== false;
    }

    get ffmpegInstallHint(): string {
        return this.config?.ffmpegInstallHint ?? '';
    }

    private config: Config | undefined;

    private loaded = false;

    // Each section as the form held it when it was last in step with the
    // server, as text. What save() compares against: see there.
    private baseline: { [section: string]: string } = {};

    private snapshot(form: FormGroup): { [section: string]: string } {
        const raw = form.getRawValue();
        const sections: { [section: string]: string } = {};

        for (const key of Object.keys(raw)) {
            sections[key] = JSON.stringify(raw[key]);
        }

        return sections;
    }

    private eventSubscription = this.adminService.event.subscribe(async (event: AdminEvent) => {
        if ('authenticated' in event && event.authenticated === true) {
            this.config = await this.adminService.getConfig();

            if (this.loaded && this.form?.pristine) {
                this.reset();
            }
        }

        if ('config' in event) {
            // Every save is answered twice: once in the reply to the save and
            // once more by this push, which goes to every open admin page.
            // Rebuilding the form for the second copy doubled the wait after a
            // save on a server with thousands of talkgroups and units, to show
            // exactly what was already on screen.
            const same = !!this.config && JSON.stringify(event.config) === JSON.stringify(this.config);

            this.config = event.config;

            if (!same && this.loaded && this.form?.pristine) {
                this.reset();
            }
        }

        if ('docker' in event) {
            this.docker = event.docker ?? false;
        }
    });

    @ViewChildren(MatExpansionPanel) private panels: QueryList<MatExpansionPanel> | undefined;

    constructor(
        private adminService: RdioScannerAdminService,
        private ngChangeDetectorRef: ChangeDetectorRef,
    ) { }

    // The host is always instantiated once authenticated (the tab shell keeps
    // it alive behind every tab), so the config loads on init rather than on
    // an accordion expand as before.
    ngOnInit(): void {
        this.load();
    }

    ngOnDestroy(): void {
        this.eventSubscription.unsubscribe();
    }

    async load(): Promise<void> {
        if (this.loaded) {
            return;
        }

        this.loaded = true;

        if (!this.config) {
            this.config = await this.adminService.getConfig();
        }

        this.reset();
    }

    closeAll(): void {
        this.panels?.forEach((panel) => panel.close());
    }

    reset(config = this.config, options?: { dirty?: boolean }): void {
        this.loaded = true;

        this.form = this.adminService.newConfigForm(config);

        // An import hands in a configuration the server has not seen, so its
        // sections are measured against the one it has.
        this.baseline = this.snapshot(config === this.config ? this.form : this.adminService.newConfigForm(this.config));

        this.form.statusChanges.subscribe(() => {
            this.ngChangeDetectorRef.markForCheck();
        });

        this.groups.valueChanges.subscribe(() => {
            this.systems.controls.forEach((system) => {
                const talkgroups = system.get('talkgroups') as FormArray;

                talkgroups.controls.forEach((talkgroup) => {
                    const groupId = talkgroup.get('groupId') as FormControl;

                    groupId.updateValueAndValidity({ onlySelf: true });

                    if (groupId.errors) {
                        groupId.markAsTouched({ onlySelf: true });
                    }
                });
            });
        });

        this.tags.valueChanges.subscribe(() => {
            this.systems.controls.forEach((system) => {
                const talkgroups = system.get('talkgroups') as FormArray;

                talkgroups.controls.forEach((talkgroup) => {
                    const tagId = talkgroup.get('tagId') as FormControl;

                    tagId.updateValueAndValidity({ onlySelf: true });

                    if (tagId.errors) {
                        tagId.markAsTouched({ onlySelf: true });
                    }
                });
            });
        });

        if (options?.dirty === true) {
            this.form.markAsDirty();
        }

        this.ngChangeDetectorRef.markForCheck();
    }

    /** True while a save is on its way to the server. */
    saving = false;

    async save(): Promise<void> {
        if (!this.form) return;

        // Only the sections that were edited are sent, measured against the
        // form as it was built rather than against what the server sent.
        //
        // The two are never written the same way — the server lists a
        // system's fields in a different order from the form, and sends
        // fields the form does not hold — so compared directly, systems,
        // options, patches and dirwatches looked changed on every save.
        // Switching one option therefore sent every talkgroup and unit there
        // is, for the server to write again.
        const raw = this.form.getRawValue();
        const payload: any = {};

        for (const key of Object.keys(raw)) {
            if (JSON.stringify(raw[key]) !== this.baseline[key]) {
                payload[key] = raw[key];
            }
        }

        if (Object.keys(payload).length === 0) {
            this.form.markAsPristine();
            return;
        }

        // One save at a time: the form stays dirty until the server answers,
        // so the button stays live, and a second click would send the same
        // new rows twice.
        if (this.saving) return;

        this.saving = true;

        try {
            const saved = await this.adminService.saveConfig(payload);

            // Only a save the server accepted clears the edits. The form used
            // to be marked pristine before the request went out and the answer
            // was never looked at. A refused save then showed as saved, with
            // Save disabled; a failed one was worse, because the server pushes
            // its unchanged config after a failure and a pristine form takes
            // that push as the new truth — every unsaved edit in every tab
            // replaced, with a seven-second toast as the only trace.
            //
            // Rebuilt from what the server stored, so rows added in this save
            // pick up the ids they were given and are not inserted again by
            // the next one.
            if (saved) {
                this.config = saved;

                this.reset();
            }

        } finally {
            this.saving = false;

            this.ngChangeDetectorRef.markForCheck();
        }
    }
}
