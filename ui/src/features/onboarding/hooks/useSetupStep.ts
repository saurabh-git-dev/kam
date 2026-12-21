import { authKeys } from "../../../shared/api/hooks/auth"
import { setOnboardingOptions, showOnboardingOptions } from "../../../shared/api/hooks/settings"
import { useAction } from "../../../shared/api/useAction"
import type { SetupStep } from "../../../shared/lib/me"

const after: Record<SetupStep, string> = {
    team: "email",
    email: "project",
    project: "people",
    people: "card",
}

/** The server keeps the step, so a reload or another sign-in goes on where Root was. */
export function useSetupStep(step: SetupStep) {
    const go = useAction(setOnboardingOptions(), [authKeys.me(), showOnboardingOptions().queryKey])
    return {
        next: () => go.mutate(after[step]),
        /** Leaves out the steps after this one too. The start page lists what is left. */
        leave: () => go.mutate("card"),
        last: after[step] === "card",
        busy: go.isPending,
        error: go.error,
    }
}

export type StepProps = { steps: ReturnType<typeof useSetupStep> }
