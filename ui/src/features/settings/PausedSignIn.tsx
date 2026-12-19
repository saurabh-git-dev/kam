import type { PausedSignInRow as Paused, ResumeSignInInput } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { pausedSignInOptions, resumeSignInOptions } from "../../shared/api/hooks/settings"
import { ErrorText } from "../../shared/components/ErrorText"
import { useChange } from "./hooks/useSettings"
import { List, Row, RowText } from "./components/Kit/Lists"

/** The people of some rows, once each. */
const people = (rows: Paused[]) =>
    [...new Set(rows.map((r) => r.person).filter(Boolean))].join(", ")

/** What a restore turned off for now, kept so Root can turn it on again once it works on this server. */
export function PausedSignIn() {
    const list = useQuery(pausedSignInOptions())
    const resume = useChange(resumeSignInOptions())
    const rows = list.data ?? []
    if (!rows.length) return null
    const providers = rows.filter((r) => r.kind === "provider")
    const passkeys = rows.filter((r) => r.kind === "passkey")
    const steps = rows.filter((r) => r.kind === "two_step" || r.kind === "rules")
    const entry = (key: string, name: string, about: string, body: ResumeSignInInput) => (
        <Row key={key}>
            <RowText title={name} about={about} />
            <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={resume.isPending}
                onClick={() => resume.mutate(body)}
            >
                Turn on again
            </Button>
        </Row>
    )
    return (
        <section aria-label="Turned off after a restore" className="mb-5">
            <h3 className="mb-1 font-semibold">Turned off after a restore</h3>
            <p className="mb-3 text-muted">
                These may not have worked on this server, so the restore turned them off. Nothing
                was deleted. Turn each on again once it works here, for example after adding this
                address at the provider.
            </p>
            <List label="Turned off">
                {providers.map((r) =>
                    entry("p" + r.id, r.provider || "A provider", "Sign-in provider", {
                        kind: "provider",
                        id: r.id,
                    }),
                )}
                {passkeys.length > 0 &&
                    entry("passkeys", `Passkeys (${passkeys.length})`, people(passkeys), {
                        kind: "passkey",
                    })}
                {steps.length > 0 &&
                    entry(
                        "steps",
                        "Two-step sign-in",
                        [
                            people(steps),
                            steps.some((r) => r.kind === "rules") &&
                                "and the rules that ask for it",
                        ]
                            .filter(Boolean)
                            .join(" "),
                        { kind: "two_step" },
                    )}
            </List>
            <ErrorText error={resume.error} />
        </section>
    )
}
