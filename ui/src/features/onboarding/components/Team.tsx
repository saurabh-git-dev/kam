import { Button } from "@kam/ui"
import { renameKamOptions } from "../../../shared/api/hooks/settings"
import { ErrorText } from "../../../shared/components/ErrorText"
import type { Me } from "../../../shared/lib/me"
import { productName } from "../../../shared/lib/product"
import { TimeZoneField } from "../../account/TimeZone"
import { AuthPage } from "../../sign-in/AuthPage"
import { Logo } from "../../settings/components/General/Logo"
import { fieldsOf } from "../../settings/fieldsOf"
import { useSettingsChange } from "../../settings/hooks/useSettingsChange"
import type { StepProps } from "../hooks/useSetupStep"
import { Skip } from "./Skip"

export function Team({ me, steps }: StepProps & { me: Me }) {
    const rename = useSettingsChange(renameKamOptions(), steps.next)
    return (
        <AuthPage title="Your team" about="Everyone sees this name and logo.">
            <form id="team" onSubmit={(event) => rename.mutate({ name: fieldsOf(event).name })}>
                <label>
                    Name
                    <input
                        name="name"
                        maxLength={120}
                        defaultValue={me.instance === productName ? "" : me.instance}
                        placeholder="Such as Acme"
                        required
                        autoFocus
                    />
                </label>
            </form>
            <Logo className="" />
            <TimeZoneField />
            <ErrorText error={rename.error} />
            <Button
                type="submit"
                form="team"
                size="lg"
                className="w-full"
                disabled={rename.isPending || steps.busy}
            >
                Continue
            </Button>
            <Skip steps={steps} />
        </AuthPage>
    )
}
