import { Refused } from "../../shared/lib/request"

/** The status of a refused answer, and 0 when kam could not be reached. */
export function statusOf(problem: unknown) {
    return problem instanceof Refused ? problem.status : 0
}
