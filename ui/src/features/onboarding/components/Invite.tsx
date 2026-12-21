import { useState } from "react"
import { Button } from "@kam/ui"
import { AuthPage } from "../../sign-in/AuthPage"
import {
    PersonForm,
    PersonMade,
    type MadePerson,
} from "../../settings/components/People/PersonForm"
import type { StepProps } from "../hooks/useSetupStep"
import { Next, Skip } from "./Skip"

export function Invite({ steps }: StepProps) {
    const [made, setMade] = useState<MadePerson>()
    if (made)
        return (
            <AuthPage title={`${made.name} is added`}>
                <PersonMade person={made} />
                <div className="grid gap-2">
                    <Next steps={steps}>Finish</Next>
                    <Button
                        variant="outline"
                        size="lg"
                        className="w-full"
                        onClick={() => setMade(undefined)}
                    >
                        Invite another
                    </Button>
                </div>
            </AuthPage>
        )
    return (
        <AuthPage title="Invite people" about="They choose their own password through a link.">
            <PersonForm short onMade={setMade}>
                {(busy) => (
                    <Button type="submit" size="lg" className="w-full" disabled={busy}>
                        Add person
                    </Button>
                )}
            </PersonForm>
            <Skip steps={steps} />
        </AuthPage>
    )
}
