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

export const suggestRatings = (
    ratingMedians: components['schemas']['RatingMedians'] | undefined,
    report: components['schemas']['UserReport']
) => ({
    total: ratingMedians?.total_median ?? calculateCombinedRating(report),
    controllerSupport: ratingMedians?.controller_support_median
        ?? report.rating.controller_support_rating
        ?? ControllerSupportRating.None,
    mixedInput: ratingMedians?.mixed_input_median ?? report.mixed_input?.rating,
    steamInputAPI: ratingMedians?.steaminputapi_median ?? report.steaminputapi_support?.rating
});
