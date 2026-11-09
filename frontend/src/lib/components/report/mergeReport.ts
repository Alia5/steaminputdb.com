import type { components } from '#lib/api/openapi.js';
import { ControllerSupportRating, type ControllerSupportRatingValue } from '#lib/api/steaminputdbEnums.js';

const NOTES_SEPARATOR = '\n\n---\n\n';
const USER_NOTES_PREFIX = '## ⚠️ EDIT USER NOTES ⚠️\n\n';
const NEWER_REPORT_BIAS = 2;

const joinNotes = (current: string | undefined, reported: string | undefined) => {
    if (!reported?.trim()) {
        return current;
    }
    if (!current?.trim()) {
        return `${USER_NOTES_PREFIX}${reported}`;
    }
    return `${current}${NOTES_SEPARATOR}${USER_NOTES_PREFIX}${reported}`;
};

const weightedRating = (
    current: ControllerSupportRatingValue | undefined,
    reported: ControllerSupportRatingValue | undefined,
    existingWeight: number
) => {
    if (reported === undefined || reported === ControllerSupportRating.None) {
        return current;
    }
    if (current === undefined || current === ControllerSupportRating.None) {
        return reported;
    }
    return Math.round(
        (current * existingWeight + reported * NEWER_REPORT_BIAS) / (existingWeight + NEWER_REPORT_BIAS)
    ) as ControllerSupportRatingValue;
};

const withoutDeselected = <T, R extends {
    selected: boolean;
}>(
    entries: T[],
    reported: R[],
    isSame: (entry: T, reportedEntry: R) => boolean
) => entries.filter(
    (entry) => !reported.some((reportedEntry) => !reportedEntry.selected && isSame(entry, reportedEntry))
);

const withUpdated = <T, R>(
    entries: T[],
    reported: R[],
    isSame: (entry: T, reportedEntry: R) => boolean,
    toEntry: (reportedEntry: R, existing: T) => T
) => entries.map((entry) => {
    const reportedEntry = reported.find((listedEntry) => isSame(entry, listedEntry));
    return reportedEntry ? toEntry(reportedEntry, entry) : entry;
});

const withSelected = <T, R extends {
    selected: boolean;
}>(
    entries: T[],
    reported: R[],
    isSame: (entry: T, reportedEntry: R) => boolean,
    toEntry: (reportedEntry: R) => T
) => [
    ...entries,
    ...reported
        .filter((reportedEntry) =>
            reportedEntry.selected && !entries.some((entry) => isSame(entry, reportedEntry)))
        .map((reportedEntry) => toEntry(reportedEntry))
];

const mergeSelection = <T, R extends {
    selected: boolean;
}>(
    current: T[] | null | undefined,
    reported: R[] | null | undefined,
    isSame: (entry: T, reportedEntry: R) => boolean,
    toEntry: (reportedEntry: R, existing?: T) => T
) => {
    if (!reported?.length) {
        return current;
    }
    return withSelected(
        withUpdated(withoutDeselected(current ?? [], reported, isSame), reported, isSame, toEntry),
        reported,
        isSame,
        toEntry
    );
};

export const mergeReport = (
    siDBInfo: components['schemas']['SIDBControllerSupport'] | undefined,
    report: components['schemas']['UserReport']
): components['schemas']['SIDBControllerSupport'] => {
    const existingWeight = Math.max(siDBInfo?.approved_user_report_count ?? 0, 1);
    return {
        approved_user_report_count: siDBInfo?.approved_user_report_count ?? 0,
        steaminputdb_rating_total:
            weightedRating(
                siDBInfo?.steaminputdb_rating_total,
                report.rating.steaminputdb_rating_total,
                existingWeight
            )
            ?? ControllerSupportRating.None,
        controller_support_rating:
            weightedRating(
                siDBInfo?.controller_support_rating,
                report.rating.controller_support_rating,
                existingWeight
            )
            ?? ControllerSupportRating.None,
        controller_support_notes: joinNotes(
            siDBInfo?.controller_support_notes,
            report.general_notes
        ),
        glyphs: {
            autodetect: report.glyphs?.autodetect ?? siDBInfo?.glyphs?.autodetect,
            manual_select: report.glyphs?.manual_select ?? siDBInfo?.glyphs?.manual_select,
            notes: joinNotes(
                siDBInfo?.glyphs?.notes,
                report.glyphs?.notes
            ),
            controllers: mergeSelection(
                siDBInfo?.glyphs?.controllers,
                report.glyphs?.controllers,
                (entry, reportedEntry) => entry.controller_type === reportedEntry.controller_type,
                (reportedEntry, existing) => ({
                    controller_type: reportedEntry.controller_type,
                    notes: reportedEntry.notes?.trim() ? reportedEntry.notes : existing?.notes
                })
            )
        },
        hw_feature_notes: joinNotes(siDBInfo?.hw_feature_notes, report.hw_features?.notes),
        hw_features: mergeSelection(
            siDBInfo?.hw_features,
            report.hw_features?.features,
            (entry, reportedEntry) =>
                entry.feature === reportedEntry.feature && entry.controller_family === reportedEntry.controller_family,
            (reportedEntry, existing) => ({
                feature: reportedEntry.feature,
                controller_family: reportedEntry.controller_family,
                notes: reportedEntry.notes?.trim() ? reportedEntry.notes : existing?.notes
            })
        ),
        mixed_input: {
            type: report.mixed_input?.type
                ?? siDBInfo?.mixed_input?.type,
            glyph_flicker: report.mixed_input?.glyph_flicker
                ?? siDBInfo?.mixed_input?.glyph_flicker,
            rating: weightedRating(
                siDBInfo?.mixed_input?.rating,
                report.mixed_input?.rating,
                existingWeight
            ),
            notes: joinNotes(
                siDBInfo?.mixed_input?.notes,
                report.mixed_input?.notes
            ),
            mixed_input_mods: [
                ...(siDBInfo?.mixed_input?.mixed_input_mods ?? []),
                ...(report.controller_support_mods ?? [])
            ].filter(
                (mod, idx, mods) => mods.findIndex((otherMod) => otherMod.url === mod.url) === idx
            )
        },
        steaminputapi_support: {
            steam_input_type: report.steaminputapi_support?.type
                ?? siDBInfo?.steaminputapi_support?.steam_input_type,
            camera_support:
                report.steaminputapi_support?.camera_support_type
                ?? siDBInfo?.steaminputapi_support?.camera_support,
            pixels_per_360: report.steaminputapi_support?.pixels_per_360
                || siDBInfo?.steaminputapi_support?.pixels_per_360,
            rating: weightedRating(
                siDBInfo?.steaminputapi_support?.rating,
                report.steaminputapi_support?.rating,
                existingWeight
            ),
            notes: joinNotes(
                siDBInfo?.steaminputapi_support?.notes,
                report.steaminputapi_support?.notes
            ),
            glyphs: mergeSelection(
                siDBInfo?.steaminputapi_support?.glyphs,
                report.steaminputapi_support?.glyphs,
                (entry, reportedEntry) => entry === reportedEntry.type,
                (reportedEntry) => reportedEntry.type
            ),
            support_tags: mergeSelection(
                siDBInfo?.steaminputapi_support?.support_tags,
                report.steaminputapi_support?.tags,
                (entry, reportedEntry) => entry === reportedEntry.tag,
                (reportedEntry) => reportedEntry.tag
            )
        }
    };
};
