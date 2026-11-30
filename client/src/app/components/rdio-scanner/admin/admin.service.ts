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

import { HttpClient, HttpErrorResponse, HttpHeaders } from '@angular/common/http';
import { EventEmitter, Injectable, OnDestroy } from '@angular/core';
import { AbstractControl, FormArray, FormBuilder, FormGroup, ValidationErrors, ValidatorFn, Validators } from '@angular/forms';
import { MatSnackBar } from '@angular/material/snack-bar';
import { firstValueFrom, timer } from 'rxjs';
import { AppUpdateService } from '../../../shared/update/update.service';
import { LED_NAMES } from '../led-colors';
import { readAdminToken, writeAdminToken } from './admin-token';

export interface Access {
    _id?: string;
    code?: string;
    expiration?: Date;
    ident?: string;
    limit?: number;
    order?: number;
    systems?: {
        id: number;
        talkgroups: {
            id: number;
        }[] | number[] | '*';
    }[] | number[] | '*';
}

export interface AdminEvent {
    authenticated?: boolean;
    config?: Config;
    docker?: boolean;
    passwordNeedChange?: boolean;
}

export interface AdminUpdateAvailable {
    version: string;
    branch: string;
    prerelease: boolean;
    publishedAt: string;
    htmlUrl: string;
    asset: string;
}

export interface AdminUpdates {
    repo: string;
    repoUrl: string;
    defaultRepo: string;
    customUrl: string;
    prereleases: boolean;
    currentVersion: string;
    platform: string;
    available: AdminUpdateAvailable | null;
    pending: boolean;
    checkedAt: string;
    error: string;
}

export interface ApiKey {
    _id?: string;
    disabled?: boolean;
    ident?: string;
    key?: string;
    order?: number;
    systems?: {
        id: number;
        talkgroups: number[] | '*';
    }[] | number[] | '*';
}

export interface Config {
    access?: Access[];
    apiKeys?: ApiKey[];
    dirWatch?: DirWatch[];
    downstreams?: Downstream[];
    // Read-only, reported by the server: whether an ffmpeg binary was found,
    // and the command that installs it on that host. Audio conversion silently
    // does nothing without one.
    ffmpegAvailable?: boolean;
    ffmpegInstallHint?: string;
    groups?: Group[];
    options?: Options;
    patches?: Patch[];
    systems?: System[];
    tags?: Tag[];
}

export interface PluginConfigField {
    key: string;
    type: 'text' | 'password' | 'number' | 'boolean' | 'select' | 'textarea' | 'system' | 'talkgroup';
    label: string;
    help?: string;
    default?: unknown;
    options?: { value: unknown; label: string }[];
    min?: number;
    max?: number;
    maxLength?: number;
    required?: boolean;
    placeholder?: string;
    // Show this field only while another one holds one of these values. The
    // value is kept and saved either way — hiding is presentation only.
    showIf?: { key: string; equals: unknown[] };
}

export interface PluginManifest {
    id: string;
    name: string;
    version: string;
    description: string;
    author?: string;
    license?: string;
    homepage?: string;
    minServerVersion?: string;
    maxServerVersion?: string;
    main?: string;
    web?: string;
    apiVersion?: number;
    config?: PluginConfigField[];
    tables?: { name: string; columns: unknown[] }[];
}

export interface AdminPlugin {
    pluginId: string;
    name: string;
    version: string;
    source: string;
    branch: string;
    enabled: boolean;
    installedAt: string;
    manifest?: PluginManifest;
    error?: string;
    present: boolean;
    running: boolean;
    config?: { [key: string]: unknown };
    cost?: AdminPluginCost;
    // Password fields are blanked before they reach us. This says which of them
    // actually hold a value, so the form can show "saved" instead of empty.
    configSet?: { [key: string]: boolean };
    restartRequired: boolean;
}

export interface AdminAvailablePlugin {
    repo: string;
    branch: string;
    official: boolean;
    manifest: PluginManifest;
    compatible: boolean;
    incompatible?: string;
    installed: boolean;
    updateAvailable: boolean;
}

export interface AdminPluginRepo {
    url: string;
    official: boolean;
    hasToken: boolean;
}

export interface AdminPluginRepoInput {
    url: string;
    token?: string;
}

/** One installed plugin measured against the repository it was installed from. */
export interface AdminPluginUpdate {
    pluginId: string;
    name: string;
    installedVersion: string;
    latestVersion?: string;
    repo: string;
    branch: string;
    updateAvailable: boolean;
    compatible: boolean;
    incompatible?: string;
    // Why this one plugin could not be checked. The rest of the report is still
    // good — an unreachable repository does not invalidate the others.
    error?: string;
}

export interface AdminPluginUpdatesResponse {
    updates: AdminPluginUpdate[];
    updateCount: number;
}

/** What a plugin has actually cost the server, measured at dispatch. */
export interface AdminPluginCost {
    pluginId: string;
    point?: string;
    verb?: string;
    calls: number;
    failures: number;
    timeouts: number;
    vetoes: number;
    // Handlers passed over because the call had no time budget left. Not a
    // failure — nothing went wrong, there was simply nothing to spend.
    skipped: number;
    totalMs: number;
    maxMs: number;
    averageMs: number;
    lastAt?: string;
}

export interface AdminPluginsResponse {
    plugins: AdminPlugin[];
    repos: AdminPluginRepo[];
    serverVersion: string;
    pluginsDir: string;
    // Per point, most expensive first. "Which plugin" and "doing what" are
    // different questions, and the second decides whether to disable it or
    // move its work off the ingest path.
    cost?: AdminPluginCost[];
}

export interface DirWatch {
    _id?: string;
    delay?: number;
    deleteAfter?: boolean;
    directory?: string;
    disabled?: boolean;
    extension?: string;
    frequency?: number;
    mask?: string;
    order?: number;
    systemId?: number;
    talkgroupId?: number;
    type?: string;
}

/**
 * A set of talkgroups on one system that carry the same conversation.
 *
 * The server collapses the copies that arrive on each member into one call,
 * filed under `talkgroupId` and carrying the whole set as its patches.
 */
export interface Patch {
    _id?: string;
    disabled?: boolean;
    label?: string;
    order?: number;
    systemId?: number;
    /** Derived by the server from the top of the ranked list; not edited. */
    talkgroupId?: number;
    primaryTalkgroupId?: number;
    /**
     * The members in display order, which is the ranking: the surviving call
     * files under the highest-listed talkgroup that actually received a copy.
     */
    talkgroups?: number[];
    /**
     * How far apart, in seconds, this patch's recorders may stamp the copies
     * of one transmission. Zero means they must match exactly.
     */
    delay?: number;
}

export interface Downstream {
    _id?: string;
    apiKey?: string;
    disabled?: boolean;
    order?: number;
    systems?: {
        id?: number;
        id_as?: number;
        talkgroups?: {
            id: number;
            id_as?: number;
        }[] | number[] | '*';
    }[] | number[] | '*';
    url?: string;
}

export interface Group {
    _id?: number;
    label?: string;
}

export interface Log {
    _id: number;
    dateTime: Date;
    level: number;
    message: string;
}

export interface LogsQuery {
    count: number;
    dateStart: Date;
    dateStop: Date;
    options: LogsQueryOptions;
    logs: Log[];
}

export interface LogsQueryOptions {
    category?: string;
    date?: Date;
    level?: 'error' | 'info' | 'warn';
    limit: number;
    offset: number;
    search?: string;
    sort: number;
}

export interface Options {
    afsSystems?: string;
    audioConversion?: 0 | 1 | 2 | 3;
    autoDetectPatches?: boolean;
    autoPopulate?: boolean;
    branding?: string;
    dimmerDelay?: number;
    disableDuplicateDetection?: boolean;
    duplicateDetectionTimeFrame?: number;
    email?: string;
    keypadBeeps?: string;
    maxClients?: number;
    playbackGoesLive?: boolean;
    pruneDays?: number;
    logPruneDays?: number;
    logPruneCount?: number;
    dualLed?: boolean;
    wigWagLed?: boolean;
    searchPatchedTalkgroups?: boolean;
    showListenerStats?: boolean;
    showListenersCount?: boolean;
    sortByGroups?: boolean;
    sortByTags?: boolean;
    sortTalkgroups?: boolean;
    tagsToggle?: boolean;
    time12hFormat?: boolean;
    umamiUrl?: string;
    umamiWebsiteId?: string;
}

export interface System {
    _id?: number;
    autoPopulate?: boolean;
    blacklists?: string;
    id?: number;
    label?: string;
    led?: string | null;
    led2?: string | null;
    order?: number | null;
    talkgroups?: Talkgroup[];
    units?: Unit[];
    delay?: number;
    alert?: string | null;
}

export interface Tag {
    _id?: number;
    label?: string;
}

export interface Talkgroup {
    frequency?: number | null;
    groupId?: number;
    id?: number;
    label?: string;
    led?: string | null;
    led2?: string | null;
    name?: string;
    order?: number;
    tagId?: number;
    delay?: number;
    alert?: string | null;
}

export interface Unit {
    id?: number | null;
    label?: string;
    order?: number;
}

export interface StatsOverview {
    totalCalls: number;
    activeSystems: number;
    activeTalkgroups: number;
}

/** UTC-anchored hour bucket. Counts calls in [startUtc, startUtc + 1h). */
export interface StatsHourBucket {
    startUtc: string;
    count: number;
}

export interface StatsTopTalkgroup {
    systemId: number;
    systemLabel: string;
    talkgroupId: number;
    talkgroupLabel: string;
    talkgroupName: string;
    count: number;
}

export interface StatsTopSystem {
    systemId: number;
    systemLabel: string;
    count: number;
}

export interface StatsTopUnit {
    systemId: number;
    systemLabel: string;
    unitId: number;
    unitLabel: string;
    count: number;
}

export interface StatsLastHourTalkgroup {
    systemId: number;
    systemLabel: string;
    talkgroupId: number;
    talkgroupLabel: string;
    talkgroupName: string;
    count: number;
    lastCall: string;
}

export interface StatsTalkgroupUnit {
    unitId: number;
    unitLabel: string;
    count: number;
    lastCall: string;
}

export interface StatsListenerBucket {
    startUtc: string;
    avg: number;
    peak: number;
}

export interface StatsTopCategory {
    label: string;
    count: number;
}

export interface StatsResponse {
    overview: StatsOverview;
    /**
     * Hour-granular UTC counts for the last 30 days (max 720 entries).
     * All time-series charts and derived overview cards (Today, Week,
     * Month, Avg/Day, Peak Hour) are bucketed from this in the
     * browser's local timezone — wire format stays pure UTC.
     */
    hourBuckets: StatsHourBucket[];
    /**
     * Dense 10-minute call counts for the last 48 hours — used by the
     * short filter ranges. Zeros mean no calls, same as hourBuckets.
     */
    callFineBuckets?: StatsHourBucket[];
    /** 5-minute counts over the last 6 hours, for the 1-hour range. */
    callMicroBuckets?: StatsHourBucket[];
    topTalkgroups: StatsTopTalkgroup[];
    topSystems: StatsTopSystem[];
    /**
     * Option-aware "Top ..." ranking: by group when Sort By Groups is on,
     * by tag when Sort By Tags is on, else by system.
     */
    topCategories?: StatsTopCategory[];
    topCategoriesKind?: string;
    topUnits: StatsTopUnit[];
    lastHourTalkgroups: StatsLastHourTalkgroup[];
    /**
     * 10-minute-granular listener averages/peaks, sparse: absent slots mean
     * the server was down, a present bucket with avg 0 means nobody
     * listening. Absent entirely on the public endpoint unless
     * showListenerStats is on.
     */
    listenerBuckets?: StatsListenerBucket[];
    /** Configured inventory counts, from the server's in-memory config. */
    configuredSystems?: number;
    configuredTalkgroups?: number;
    configuredUnits?: number;
}

enum url {
    config = 'config',
    login = 'login',
    logout = 'logout',
    logs = 'logs',
    password = 'password',
    stats = 'stats',
}



@Injectable()
export class RdioScannerAdminService implements OnDestroy {
    event = new EventEmitter<AdminEvent>();

    get authenticated() {
        return !!this.token;
    }

    get docker() {
        return this._docker;
    }

    get passwordNeedChange() {
        return this._passwordNeedChange;
    }

    private configWebSocket: WebSocket | undefined;

    private _docker = false;

    private _passwordNeedChange = false;

    private get token(): string {
        return readAdminToken();
    }

    private set token(token: string) {
        writeAdminToken(token);
    }

    constructor(
        appUpdateService: AppUpdateService,
        private matSnackBar: MatSnackBar,
        private ngFormBuilder: FormBuilder,
        private ngHttpClient: HttpClient,
    ) {
        this.configWebSocketOpen();
    }

    ngOnDestroy(): void {
        this.event.complete();

        this.configWebSocketClose();
    }

    async changePassword(currentPassword: string, newPassword: string): Promise<void> {
        try {
            const res = await firstValueFrom(this.ngHttpClient.post<{ passwordNeedChange: boolean }>(
                this.getUrl(url.password),
                { currentPassword, newPassword },
                { headers: this.getHeaders(), responseType: 'json' },
            ));

            this._passwordNeedChange = res.passwordNeedChange;

            this.event.next({ passwordNeedChange: this.passwordNeedChange });

        } catch (error) {
            this.errorHandler(error);

            throw error;

        }
    }

    async getConfig(): Promise<Config> {
        try {
            const res = await firstValueFrom(this.ngHttpClient.get<{
                config: Config;
                docker: boolean;
                passwordNeedChange: boolean;
            }>(
                this.getUrl(url.config),
                { headers: this.getHeaders(), responseType: 'json' },
            ));

            if (res.docker !== this._docker) {
                this._docker = res.docker;

                this.event.emit({ docker: this.docker })
            }

            if (res.passwordNeedChange !== this._passwordNeedChange) {
                this._passwordNeedChange = res.passwordNeedChange;

                this.event.emit({ passwordNeedChange: this.passwordNeedChange });
            }

            return res.config;

        } catch (error) {
            this.errorHandler(error);
        }

        return {};
    }

    getLeds(): string[] {
        return LED_NAMES;
    }

    async getLogs(options: LogsQueryOptions): Promise<LogsQuery | undefined> {
        try {
            const res = await firstValueFrom(this.ngHttpClient.post<LogsQuery>(
                this.getUrl(url.logs),
                options,
                { headers: this.getHeaders(), responseType: 'json' },
            ));

            return res;

        } catch (error) {
            this.errorHandler(error);

            return undefined;
        }
    }

    async getStats(): Promise<StatsResponse | undefined> {
        try {
            // Server response is pure UTC — hourBuckets carry RFC3339
            // startUtc and the client bins them in the browser's TZ for
            // display. One shared snapshot regardless of the dashboard's
            // range filter: every range is sliced client-side, so switching
            // ranges costs no request.
            const res = await firstValueFrom(this.ngHttpClient.get<StatsResponse>(
                this.getUrl(url.stats),
                { headers: this.getHeaders(), responseType: 'json' },
            ));

            return res;

        } catch (error) {
            this.errorHandler(error);

            return undefined;
        }
    }

    async getTalkgroupUnits(systemId: number, talkgroupId: number): Promise<StatsTalkgroupUnit[] | undefined> {
        try {
            const res = await firstValueFrom(this.ngHttpClient.get<StatsTalkgroupUnit[]>(
                `${this.getUrl(url.stats)}/talkgroup-units?system=${systemId}&talkgroup=${talkgroupId}`,
                { headers: this.getHeaders(), responseType: 'json' },
            ));

            return res;

        } catch (error) {
            this.errorHandler(error);

            return undefined;
        }
    }

    async login(password: string): Promise<boolean> {
        try {
            const res = await firstValueFrom(this.ngHttpClient.post<{
                passwordNeedChange: boolean,
                token: string
            }>(
                this.getUrl(url.login),
                { password },
                { headers: this.getHeaders(), responseType: 'json' },
            ));

            this.token = res.token;

            this._passwordNeedChange = res.passwordNeedChange;

            this.event.emit({
                authenticated: this.authenticated,
                passwordNeedChange: res.passwordNeedChange,
            });

            this.configWebSocketOpen();

            return !!this.token;

        } catch (error) {
            this.errorHandler(error);

            return false;
        }
    }

    async logout(): Promise<boolean> {
        try {
            // Awaited, which is also what sends it. HttpClient builds a cold
            // observable: nothing goes on the wire until something subscribes,
            // and this call was left unsubscribed — so Logout cleared the
            // token from this browser and never told the server, where it
            // stayed valid until a restart or five later logins pushed it out.
            //
            // A failure here must not keep someone signed in on this screen,
            // so it is swallowed and the local sign-out below still happens.
            try {
                await firstValueFrom(this.ngHttpClient.post(
                    this.getUrl(url.logout),
                    null,
                    { headers: this.getHeaders(), responseType: 'text' },
                ));
            } catch {
                // The server is unreachable or already forgot the token.
            }

            this.configWebSocketClose();

            this.token = '';

            this.event.emit({ authenticated: this.authenticated });

            return true;

        } catch (error) {
            this.errorHandler(error);

            return false;
        }
    }

    /**
     * Sends a configuration change. Resolves with the configuration as the
     * server stored it, or null if the save was refused or failed — the caller
     * needs to tell those apart, and returning the request back, as this used
     * to, made a failure look exactly like a success.
     */
    async saveConfig(config: Config): Promise<Config | null> {
        try {
            const res = await firstValueFrom(this.ngHttpClient.put<{ config: Config }>(
                this.getUrl(url.config),
                config,
                { headers: this.getHeaders(), responseType: 'json' },
            ));

            return res.config;

        } catch (error) {
            if (error instanceof HttpErrorResponse && error.status === 500 && error.error?.errors) {
                const sections = Object.keys(error.error.errors).join(', ');
                this.matSnackBar.open(`Config save failed for: ${sections}`, '', { duration: 7000 });
            } else {
                this.errorHandler(error);
            }

            return null;
        }
    }

    newAccessForm(access?: Access): FormGroup {
        return this.ngFormBuilder.group({
            _id: [access?._id],
            code: [access?.code, [Validators.required, this.validateAccessCode()]],
            expiration: [access?.expiration],
            ident: [access?.ident, Validators.required],
            limit: [access?.limit],
            order: [access?.order],
            systems: [access?.systems, Validators.required],
        });
    }

    newApiKeyForm(apiKey?: ApiKey): FormGroup {
        return this.ngFormBuilder.group({
            _id: [apiKey?._id],
            disabled: [apiKey?.disabled],
            ident: [apiKey?.ident, Validators.required],
            key: [apiKey?.key, [Validators.required, this.validateApiKey()]],
            order: [apiKey?.order],
            systems: [apiKey?.systems, Validators.required],
        });
    }

    newConfigForm(config?: Config): FormGroup {
        return this.ngFormBuilder.group({
            access: this.ngFormBuilder.array(config?.access?.map((access) => this.newAccessForm(access)) || []),
            apiKeys: this.ngFormBuilder.array(config?.apiKeys?.map((apiKey) => this.newApiKeyForm(apiKey)) || []),
            dirWatch: this.ngFormBuilder.array(config?.dirWatch?.map((dirWatch) => this.newDirWatchForm(dirWatch)) || []),
            downstreams: this.ngFormBuilder.array(config?.downstreams?.map((downstream) => this.newDownstreamForm(downstream)) || []),
            groups: this.ngFormBuilder.array(config?.groups?.map((group) => this.newGroupForm(group)) || []),
            options: this.newOptionsForm(config?.options),
            patches: this.ngFormBuilder.array(config?.patches?.map((patch) => this.newPatchForm(patch)) || []),
            systems: this.newIdFormArray(config?.systems?.map((system) => this.newSystemForm(system)) || []),
            tags: this.ngFormBuilder.array(config?.tags?.map((tag) => this.newTagForm(tag)) || []),
        });
    }

    newDirWatchForm(dirWatch?: DirWatch): FormGroup {
        return this.ngFormBuilder.group({
            _id: [dirWatch?._id],
            delay: [typeof dirWatch?.delay === 'number' ? Math.max(2000, dirWatch?.delay) : 2000],
            deleteAfter: [dirWatch?.deleteAfter],
            directory: [dirWatch?.directory, [Validators.required, this.validateDirectory()]],
            disabled: [dirWatch?.disabled],
            extension: [dirWatch?.extension, this.validateExtension()],
            frequency: [dirWatch?.frequency, Validators.min(0)],
            mask: [dirWatch?.mask, this.validateMask()],
            order: [dirWatch?.order],
            systemId: [dirWatch?.systemId, this.validateDirwatchSystemId()],
            talkgroupId: [dirWatch?.talkgroupId, this.validateDirwatchTalkgroupId()],
            type: [dirWatch?.type],
        });
    }

    newDownstreamForm(downstream?: Downstream): FormGroup {
        return this.ngFormBuilder.group({
            _id: [downstream?._id],
            apiKey: [downstream?.apiKey, [Validators.required, this.validateApiKey()]],
            disabled: [downstream?.disabled],
            order: [downstream?.order],
            systems: [downstream?.systems, Validators.required],
            url: [downstream?.url, [Validators.required, this.validateUrl(), this.validateDownstreamUrl()]],
        });
    }

    newPatchForm(patch?: Patch): FormGroup {
        return this.ngFormBuilder.group({
            _id: [patch?._id],
            disabled: [patch?.disabled],
            label: [patch?.label, Validators.required],
            order: [patch?.order],
            systemId: [patch?.systemId, Validators.required],
            talkgroups: [patch?.talkgroups || [], this.validatePatchTalkgroups()],
            delay: [patch?.delay ?? 0, [Validators.min(0), Validators.max(30)]],
        });
    }

    newGroupForm(group?: Group): FormGroup {
        return this.ngFormBuilder.group({
            _id: [group?._id],
            label: [group?.label, Validators.required],
        });
    }

    newTagForm(tag?: Tag): FormGroup {
        return this.ngFormBuilder.group({
            _id: [tag?._id],
            label: [tag?.label, Validators.required],
        });
    }

    newSystemForm(system?: System): FormGroup {
        return this.ngFormBuilder.group({
            _id: [system?._id],
            autoPopulate: [system?.autoPopulate],
            blacklists: [system?.blacklists, this.validateBlacklists()],
            id: [system?.id, [Validators.required, Validators.min(1)]],
            label: [system?.label, Validators.required],
            led: [system?.led],
            led2: [system?.led2],
            order: [system?.order],
            talkgroups: this.newIdFormArray(system?.talkgroups?.map((talkgroup) => this.newTalkgroupForm(talkgroup)) || []),
            units: this.newIdFormArray(system?.units?.map((unit) => this.newUnitForm(unit)) || []),
            delay: [system?.delay ?? 0, Validators.min(0)],
            alert: [system?.alert ?? null],
        });
    }

    newTalkgroupForm(talkgroup?: Talkgroup): FormGroup {
        return this.ngFormBuilder.group({
            frequency: [talkgroup?.frequency, Validators.min(0)],
            groupId: [talkgroup?.groupId, [Validators.required, this.validateGroup()]],
            id: [talkgroup?.id, [Validators.required, Validators.min(1)]],
            label: [talkgroup?.label, Validators.required],
            led: [talkgroup?.led],
            led2: [talkgroup?.led2],
            name: [talkgroup?.name, Validators.required],
            order: [talkgroup?.order],
            tagId: [talkgroup?.tagId, [Validators.required, this.validateTag()]],
            delay: [talkgroup?.delay ?? 0, Validators.min(0)],
            alert: [talkgroup?.alert ?? null],
        });
    }

    newUnitForm(unit?: Unit): FormGroup {
        return this.ngFormBuilder.group({
            id: [unit?.id, [Validators.required, Validators.min(0)]],
            label: [unit?.label, Validators.required],
            order: [unit?.order],
        });
    }

    newOptionsForm(options?: Options): FormGroup {
        return this.ngFormBuilder.group({
            afsSystems: [options?.afsSystems, this.validateAfsSystems()],
            audioConversion: [options?.audioConversion],
            autoPopulate: [options?.autoPopulate],
            autoDetectPatches: [options?.autoDetectPatches ?? false],
            branding: [options?.branding],
            dimmerDelay: [options?.dimmerDelay, [Validators.required, Validators.min(0)]],
            disableDuplicateDetection: [options?.disableDuplicateDetection],
            dualLed: [options?.dualLed ?? false],
            wigWagLed: [options?.wigWagLed ?? false],
            duplicateDetectionTimeFrame: [options?.duplicateDetectionTimeFrame, [Validators.required, Validators.min(0)]],
            email: [options?.email],
            keypadBeeps: [options?.keypadBeeps, Validators.required],
            maxClients: [options?.maxClients, [Validators.required, Validators.min(1)]],
            playbackGoesLive: [options?.playbackGoesLive],
            pruneDays: [options?.pruneDays, [Validators.required, Validators.min(0)]],
            logPruneDays: [options?.logPruneDays, [Validators.min(0)]],
            logPruneCount: [options?.logPruneCount, [Validators.min(0)]],
			searchPatchedTalkgroups: [options?.searchPatchedTalkgroups],
			showListenerStats: [options?.showListenerStats ?? false],
			showListenersCount: [options?.showListenersCount],
            sortByGroups: [options?.sortByGroups ?? false],
            sortByTags: [options?.sortByTags ?? false],
            sortTalkgroups: [options?.sortTalkgroups],
            tagsToggle: [options?.tagsToggle],
            time12hFormat: [options?.time12hFormat],
            umamiUrl: [options?.umamiUrl],
            umamiWebsiteId: [options?.umamiWebsiteId],
        });
    }

    async transcribeCall(id: number, options?: { manual?: boolean; transcript?: string }): Promise<{ id: number; transcript: string } | undefined> {
        try {
            return await firstValueFrom(this.ngHttpClient.post<{ id: number; transcript: string }>(
                `${window.location.href}/../api/admin/transcribe`,
                {
                    id,
                    manual: !!options?.manual,
                    transcript: options?.transcript ?? '',
                },
                { headers: this.getHeaders(), responseType: 'json' },
            ));
        } catch (error) {
            this.errorHandler(error);
            return undefined;
        }
    }

    // --- plugins ----------------------------------------------------------
    //
    // Plugin management deliberately sits outside the bulk config save.
    // Installing is a long, fallible network operation, and it has no business
    // inside the transaction that writes systems, talkgroups and access codes.

    private pluginUrl(path: string): string {
        return `${window.location.href}/../api/admin/plugins${path}`;
    }

    async getPlugins(): Promise<AdminPluginsResponse> {
        return await firstValueFrom(this.ngHttpClient.get<AdminPluginsResponse>(
            this.pluginUrl(''),
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    // refresh=1 bypasses the server's listing cache. Passed when the user asked
    // for a refresh explicitly, so a just-pushed plugin shows up immediately
    // rather than after the cache expires.
    async getPluginBranches(repo: string, refresh = false): Promise<{ branches: string[] }> {
        return await firstValueFrom(this.ngHttpClient.get<{ branches: string[] }>(
            this.pluginUrl(`/branches?repo=${encodeURIComponent(repo)}${refresh ? '&refresh=1' : ''}`),
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async getPluginsAvailable(repo: string, branch: string, refresh = false): Promise<{ available: AdminAvailablePlugin[] }> {
        return await firstValueFrom(this.ngHttpClient.get<{ available: AdminAvailablePlugin[] }>(
            this.pluginUrl(`/available?repo=${encodeURIComponent(repo)}&branch=${encodeURIComponent(branch)}${refresh ? '&refresh=1' : ''}`),
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    /**
     * Checks every installed plugin against the repository and branch it came
     * from. Always fetches fresh server-side — someone pressing the button has
     * a reason to think something changed.
     */
    async getPluginUpdates(): Promise<AdminPluginUpdatesResponse> {
        return await firstValueFrom(this.ngHttpClient.get<AdminPluginUpdatesResponse>(
            this.pluginUrl('/updates'),
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async installPlugin(repo: string, branch: string, pluginId: string): Promise<unknown> {
        return await firstValueFrom(this.ngHttpClient.post(
            this.pluginUrl('/install'),
            { repo, branch, pluginId },
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async togglePlugin(pluginId: string, enabled: boolean): Promise<unknown> {
        return await firstValueFrom(this.ngHttpClient.post(
            this.pluginUrl('/toggle'),
            { pluginId, enabled },
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    /**
     * Uninstalls a plugin, optionally taking its data with it.
     *
     * Purging has to be decided here. It needs the manifest to know which
     * tables belong to the plugin, and the manifest goes with the registry row
     * — so there is no "uninstall now, purge later".
     */
    async uninstallPlugin(pluginId: string, purge = false): Promise<unknown> {
        return await firstValueFrom(this.ngHttpClient.post(
            this.pluginUrl('/uninstall'),
            { pluginId, purge },
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async purgePluginData(pluginId: string): Promise<unknown> {
        return await firstValueFrom(this.ngHttpClient.post(
            this.pluginUrl('/purge'),
            { pluginId },
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async savePluginConfig(pluginId: string, config: { [key: string]: unknown }): Promise<unknown> {
        return await firstValueFrom(this.ngHttpClient.post(
            this.pluginUrl('/config'),
            { pluginId, config },
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async savePluginRepos(repos: AdminPluginRepoInput[]): Promise<{ repos: AdminPluginRepo[] }> {
        return await firstValueFrom(this.ngHttpClient.post<{ repos: AdminPluginRepo[] }>(
            this.pluginUrl('/repos'),
            { repos },
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async getUpdates(): Promise<AdminUpdates | undefined> {
        try {
            return await firstValueFrom(this.ngHttpClient.get<AdminUpdates>(
                `${window.location.href}/../api/admin/updates`,
                { headers: this.getHeaders(), responseType: 'json' },
            ));
        } catch (error) {
            this.errorHandler(error);
            throw error;
        }
    }

    async checkUpdates(): Promise<AdminUpdates> {
        return await firstValueFrom(this.ngHttpClient.post<AdminUpdates>(
            `${window.location.href}/../api/admin/update/check`,
            {},
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async setUpdateSource(updateUrl: string, prereleases: boolean): Promise<AdminUpdates> {
        return await firstValueFrom(this.ngHttpClient.post<AdminUpdates>(
            `${window.location.href}/../api/admin/update/source`,
            { url: updateUrl, prereleases },
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async downloadUpdate(): Promise<{ ok: boolean; version: string; asset: string; pending: string; size: number }> {
        return await firstValueFrom(this.ngHttpClient.post<{ ok: boolean; version: string; asset: string; pending: string; size: number }>(
            `${window.location.href}/../api/admin/update/download`,
            {},
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    async applyUpdate(): Promise<{ ok: boolean; restarting: boolean }> {
        return await firstValueFrom(this.ngHttpClient.post<{ ok: boolean; restarting: boolean }>(
            `${window.location.href}/../api/admin/update/apply`,
            {},
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    /**
     * Restarts the server on the binary it is already running.
     *
     * Plugins load once at startup, so anything installed, updated, enabled or
     * disabled needs this before it takes effect.
     */
    async restartServer(): Promise<{ ok: boolean; restarting: boolean }> {
        return await firstValueFrom(this.ngHttpClient.post<{ ok: boolean; restarting: boolean }>(
            `${window.location.href}/../api/admin/restart`,
            {},
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    /**
     * Resolves once the server answers again, or rejects when it has not come
     * back in time.
     *
     * A restart drops this connection, so the page cannot simply wait on the
     * request it sent. Polling something cheap and unauthenticated is what
     * turns "the page went blank" into a wait with an end to it.
     */
    async waitForServer(timeoutMs = 60000): Promise<void> {
        const deadline = Date.now() + timeoutMs;

        // The server is still up for a moment after answering, so a poll that
        // starts immediately would succeed against the instance on its way out.
        await new Promise((resolve) => setTimeout(resolve, 2000));

        while (Date.now() < deadline) {
            try {
                await firstValueFrom(this.ngHttpClient.get(
                    `${window.location.href}/../api/capabilities`,
                    { responseType: 'text' },
                ));
                return;
            } catch (err) {
                await new Promise((resolve) => setTimeout(resolve, 1000));
            }
        }

        throw new Error('the server did not come back');
    }

    async cancelUpdate(): Promise<{ ok: boolean }> {
        return await firstValueFrom(this.ngHttpClient.post<{ ok: boolean }>(
            `${window.location.href}/../api/admin/update/cancel`,
            {},
            { headers: this.getHeaders(), responseType: 'json' },
        ));
    }

    private configWebSocketClose(): void {
        if (this.configWebSocket instanceof WebSocket) {
            this.configWebSocket.onclose = null;
            this.configWebSocket.onmessage = null;
            this.configWebSocket.onopen = null;

            this.configWebSocket.close();

            this.configWebSocket = undefined;
        }
    }

    private configWebSocketReconnect(): void {
        this.configWebSocketClose();

        this.configWebSocketOpen();
    }

    private configWebSocketOpen(): void {
        if (!this.token) {
            return;
        }

        const webSocketUrl = new URL(this.getUrl(url.config), window.location.href).href.replace(/^http/, 'ws');

        this.configWebSocket = new WebSocket(webSocketUrl);

        this.configWebSocket.onclose = (ev: CloseEvent) => {
            if (ev.code === 1000) {
                this.token = '';

                this.event.emit({ authenticated: this.authenticated });
            } else {
                timer(2000).subscribe(() => this.configWebSocketReconnect());
            }
        };

        this.configWebSocket.onopen = () => {
            this.configWebSocket?.send(this.token);

            if (this.configWebSocket instanceof WebSocket) {
                this.configWebSocket.onmessage = (ev: MessageEvent<string>) => {
                    this.event.emit({ config: JSON.parse(ev.data) });
                }
            }
        }
    }

    private errorHandler(error: unknown): void {
        if (!(error instanceof HttpErrorResponse)) {
            return;
        }

        if (error.status === 401) {
            this.token = '';

            this.event.emit({ authenticated: this.authenticated });

            this.configWebSocketClose();

        } else {
            this.matSnackBar.open(error.message, '', { duration: 5000 });
        }
    }

    private getHeaders(): HttpHeaders {
        return new HttpHeaders({
            Authorization: this.token || '',
        });
    }

    private getUrl(path: string): string {
        return `${window.location.href}/../api/admin${path.charAt(0) === '/' ? path : `/${path}`}`;
    }

    private validateAccessCode(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'string' || !control.value.length) {
                return null;
            }

            const access: Access[] = control.parent?.parent?.getRawValue() || [];

            const count = access.reduce((c, a) => c += a.code === control.value ? 1 : 0, 0);

            return count > 1 ? { duplicate: true } : null;
        };
    }

    private validateAfsSystems(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            return typeof control.value === 'string' && control.value.length ? /^[0-9]+(,[0-9]+)*$/.test(control.value) ? null : { invalid: true } : null;
        };
    }

    private validateApiKey(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'string' || !control.value.length) {
                return null;
            }

            const apiKeys: ApiKey[] = control.parent?.parent?.getRawValue() || [];

            const count = apiKeys.reduce((c, a) => c += a.key === control.value ? 1 : 0, 0);

            return count > 1 ? { duplicate: true } : null;
        };
    }

    private validateBlacklists(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            return typeof control.value === 'string' && control.value.length ? /^[0-9]+(,[0-9]+)*$/.test(control.value) ? null : { invalid: true } : null;
        };
    }

    private validateDirectory(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'string' || !control.value.length) {
                return null;
            }

            if (control.value.startsWith('\\')) {
                return { network: true }
            }

            const dirWatch: DirWatch[] = control.parent?.parent?.getRawValue() || [];

            const count = dirWatch.reduce((c, a) => c += a.directory === control.value ? 1 : 0, 0);

            return count > 1 ? { duplicate: true } : null;
        };
    }

    private validateDirwatchSystemId(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            const dirwatch = control.parent?.getRawValue() || {};

            const mask = dirwatch.mask || '';

            const type = dirwatch.type;

            return ['dsdplus', 'trunk-recorder', 'sdr-trunk'].includes(type) || control.value !== null || /#SYS/.test(mask) ? null : { required: true };
        };
    }

    private validateDirwatchTalkgroupId(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            const dirwatch = control.parent?.getRawValue() || {};

            const mask = dirwatch.mask || '';

            const type = dirwatch.type;

            return ['dsdplus', 'trunk-recorder', 'sdr-trunk'].includes(type) || control.value !== null || /#TG/.test(mask) ? null : { required: true };
        };
    }

    /** A patch of one talkgroup is just that talkgroup. */
    private validatePatchTalkgroups(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            const talkgroups: number[] = control.value || [];

            return talkgroups.length > 1 ? null : { tooFew: true };
        };
    }

    private validateDownstreamUrl(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'string' || !control.value.length) {
                return null;
            }

            const downstream: Downstream[] = control.parent?.parent?.getRawValue() || [];

            const count = downstream.reduce((c, a) => c += a.url === control.value ? 1 : 0, 0);

            return count > 1 ? { duplicate: true } : null;
        };
    }

    private validateExtension(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'string' || !control.value.length) {
                return null;
            }

            return /^[0-9a-zA-Z]+$/.test(control.value) ? null : { invalid: true };
        };
    }

    private validateGroup(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'number') {
                return null;
            }

            const groupIds = control.root.get('groups')?.value.map((group: Group) => group._id);

            return groupIds ? groupIds.includes(control.value) ? null : { required: true } : null;
        };
    }

    private newIdFormArray(controls: FormGroup[]): FormArray {
        const formArray = this.ngFormBuilder.array(controls);

        this.updateDuplicateIdErrors(formArray);
        formArray.valueChanges.subscribe(() => this.updateDuplicateIdErrors(formArray));

        return formArray;
    }

    private updateDuplicateIdErrors(formArray: FormArray): void {
        const counts = new Map<number, number>();

        formArray.controls.forEach((control) => {
            const id = control.get('id')?.value;

            if (typeof id === 'number') {
                counts.set(id, (counts.get(id) || 0) + 1);
            }
        });

        formArray.controls.forEach((control) => {
            const idControl = control.get('id');
            const id = idControl?.value;

            if (!idControl) {
                return;
            }

            const duplicate = typeof id === 'number' && (counts.get(id) || 0) > 1;

            if (duplicate === idControl.hasError('duplicate')) {
                return;
            }

            const errors = { ...idControl.errors };

            if (duplicate) {
                errors['duplicate'] = true;
            } else {
                delete errors['duplicate'];
            }

            idControl.setErrors(Object.keys(errors).length ? errors : null, { emitEvent: false });
        });
    }

    private validateMask(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'string') {
                return null;
            }

            const masks = ['#DATE', '#GROUP', '#HZ', '#KHZ', '#MHZ', '#SYS', '#SYSLBL', '#TAG', '#TG', '#TGAFS', '#TGHZ', '#TGKHZ', '#TGLBL', '#TGMHZ', '#TIME', '#UNIT', '#ZTIME'];

            const metas = control.value.match(/(#[A-Z]+)/g) || [];

            const count = metas.reduce((c, m) => {
                if (masks.includes(m)) {
                    c++;
                }

                return c;
            }, 0);

            return count ? null : { invalid: true };
        };
    }

    private validateTag(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'number') {
                return null;
            }

            const tagIds = control.root.get('tags')?.value.map((tag: Tag) => tag._id);

            return tagIds ? tagIds.includes(control.value) ? null : { required: true } : null;
        };
    }

    private validateUrl(): ValidatorFn {
        return (control: AbstractControl): ValidationErrors | null => {
            if (typeof control.value !== 'string' || !control.value.length) {
                return null;
            }

            return /^https?:\/\/.+$/.test(control.value) ? null : { invalid: true }
        };
    }
}
