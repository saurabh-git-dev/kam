import type { AISettingsAnswer } from "@kam/api"
import { useState } from "react"

type Mode = AISettingsAnswer["webMode"]

const about: Record<Mode, string> = {
    any: "A page can contain hidden instructions that try to mislead Pilot. A list of websites you trust is safer.",
    list: "A name includes everything below it: example.org also covers docs.example.org.",
    off: "Pilot does not look at websites.",
}

/** The websites that Pilot may search and read. Its fields belong to the form of the limits around it. */
export function Websites({ mode, sites }: { mode: Mode; sites: string[] }) {
    const [web, setWeb] = useState(mode)
    return (
        <fieldset className="grid max-w-lg gap-2">
            <legend className="sr-only">Websites</legend>
            <label>
                Websites that Pilot may search and read
                <select
                    className="block w-full"
                    name="webMode"
                    value={web}
                    onChange={(event) => setWeb(event.target.value as Mode)}
                >
                    <option value="off">None</option>
                    <option value="list">Only these websites</option>
                    <option value="any">Any website</option>
                </select>
            </label>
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
            <small className="text-muted">
                {about[web]}
                {web !== "off" &&
                    " Pilot searches and reads pages by itself when a question needs it. Each search costs 1 cent, and the text of a page makes an answer cost a little more. Pages behind a sign-in do not work. This works only while Claude answers."}
            </small>
        </fieldset>
    )
}
