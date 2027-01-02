import { Button } from "@kam/ui"
import { renameKamOptions } from "../../shared/api/hooks/settings"
import { ErrorText } from "../../shared/components/ErrorText"
import { useMe } from "../../shared/lib/me"
import { fieldsOf } from "./fieldsOf"
import { useSettingsChange } from "./hooks/useSettingsChange"
import { Section } from "./components/Kit/Layout"
import { productName } from "../../shared/lib/product"
import { BrandColor } from "./components/General/BrandColor"
import { Logo } from "./components/General/Logo"

export function General() {
    const me = useMe()
    const rename = useSettingsChange(renameKamOptions())
    return (
        <Section title="General" about={`The name, logo and brand colour of this ${productName}.`}>
            <form
                className="mb-5 grid max-w-md gap-3"
                onSubmit={(event) => rename.mutate({ name: fieldsOf(event).name })}
            >
                <label>
                    Name
                    <input name="name" maxLength={120} defaultValue={me.data?.instance} required />
                </label>
                <Button
                    type="submit"
                    variant="outline"
                    className="w-fit"
                    disabled={rename.isPending}
                >
                    Save
                </Button>
            </form>
            <ErrorText error={rename.error} />
            <Logo />
            <BrandColor />
        </Section>
    )
}
