import type { components } from './api/openapi';
import { ControllerSupportRating, SteamInputType, type ControllerSupportRatingValue } from './api/steaminputdbEnums';

/* Not rated, None, Coal, Bronze, Silver, Gold, Platinum */
export const controllerSupportCurve = [6.44, 6.44, 4.65, 2.98, 2, 1.61, 1.28];
export const mixedInputCurve = [0.48, 1.84, 3.0, 7.62, 2.45, 4.12, /* 0.37*/ 4.12];
export const siapiCurve = [3.19, 3.19, 6.16, 8.64, 8.5, 6.46, 4.2];

export const calculateCombinedRating = (
    input: {
        rating: Pick<components['schemas']['UserReportRating'], 'controller_support_rating'>;
        mixed_input?: Pick<components['schemas']['UserReportMixedInput'], 'type' | 'rating'>;
        steaminputapi_support?: Pick<components['schemas']['UserReportSIAPISupport'], 'type' | 'rating'>;
    }
) => {
    let controllerSupportWeight = 2;
    let mixedInputWeight = 1;
    let siapiWeight = 1;

    controllerSupportWeight *= controllerSupportCurve[input.rating.controller_support_rating || 0] ?? 1;
    mixedInputWeight *= mixedInputCurve[input.mixed_input?.rating || 0] ?? 1;
    siapiWeight *= siapiCurve[input.steaminputapi_support?.rating || 0] ?? 1;

    if (input.mixed_input?.type === undefined || !input.mixed_input?.rating) {
        mixedInputWeight = 0;
    }

    if (
        input.steaminputapi_support?.type === undefined ||
        !input.steaminputapi_support?.rating ||
		input.steaminputapi_support?.type === SteamInputType.None ||
		// eslint-disable-next-line eqeqeq
		input.steaminputapi_support?.rating == 1
    ) {
        siapiWeight = 0;
    }

    return Math.round(
        (
            (input.rating.controller_support_rating || 0) * controllerSupportWeight +
			(input.mixed_input?.rating || 0) * mixedInputWeight +
			(input.steaminputapi_support?.rating || 0) * siapiWeight
        ) / (
            controllerSupportWeight + mixedInputWeight + siapiWeight
        )
    ) as ControllerSupportRatingValue;


};

const NEWER_REPORT_BIAS = 2;

export const weightedRating = (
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

export const suggestedRatings = (
    siDBInfo: components['schemas']['SIDBControllerSupport'] | undefined,
    report: components['schemas']['UserReport']
) => {
    const existingWeight = Math.max(siDBInfo?.approved_user_report_count ?? 0, 1);
    return {
        total: weightedRating(
            siDBInfo?.steaminputdb_rating_total,
            report.rating.steaminputdb_rating_total,
            existingWeight
        ) ?? ControllerSupportRating.None,
        controllerSupport: weightedRating(
            siDBInfo?.controller_support_rating,
            report.rating.controller_support_rating,
            existingWeight
        ) ?? ControllerSupportRating.None,
        mixedInput: weightedRating(
            siDBInfo?.mixed_input?.rating,
            report.mixed_input?.rating,
            existingWeight
        ),
        steamInputAPI: weightedRating(
            siDBInfo?.steaminputapi_support?.rating,
            report.steaminputapi_support?.rating,
            existingWeight
        )
    };
};

export type SuggestedRatings = ReturnType<typeof suggestedRatings>;
