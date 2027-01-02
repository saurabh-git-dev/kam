import { PickField } from "../../../../shared/components/PickField"
import type { SettingsAnswer } from "@kam/api"
import { useState } from "react"

type Mode = SettingsAnswer["webMode"]

const about: Record<Mode, string> = {
    any: "A page can contain hidden instructions that try to mislead Pilot. A list of websites you trust is safer.",
    list: "A name includes everything below it: example.org also covers docs.example.org.",
    off: "Pilot does not look at websites.",
}

/** Its fields belong to the form of the limits around it. */
export function Websites({ mode, sites }: { mode: Mode; sites: string[] }) {
    const [web, setWeb] = useState(mode)
    return (
        <fieldset className="grid max-w-lg gap-2">
            <legend className="sr-only">Websites</legend>
            <div className="grid gap-1">
                Websites that Pilot may search and read
                <PickField
                    label="Websites that Pilot may search and read"
                    name="webMode"
                    value={web}
                    options={[
                        { value: "off", label: "None" },
                        { value: "list", label: "Only these websites" },
                        { value: "any", label: "Any website" },
                    ]}
                    onChange={(next) => setWeb(next as Mode)}
                />
            </div>
            {web === "list" && (
                <label>
                    Websites, one per line
                    <textarea
                        name="webSites"
                        rows={4}
                        defaultValue={sites.join("\n")}
                        placeholder={"docs.github.com\ndeveloper.mozilla.org"}
                        spellCheck={false}
                    />
                </label>
            )}
            <small className="text-ink-faint">
                {about[web]}
                {web !== "off" &&
                    " Pilot searches and reads pages in a chat where Web is turned on, with a model that can. Searches cost what the model lists in Models, and the text of a page makes an answer cost a little more. Pages behind a sign-in do not work."}
            </small>
        </fieldset>
    )
}
