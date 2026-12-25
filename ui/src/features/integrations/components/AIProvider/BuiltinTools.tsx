import type { BuiltinTool, BuiltinToolNameEnum } from "@kam/api"
import { SwitchRow } from "../../../settings/SettingsParts"
import { Switches } from "../../../settings/components/Kit/Lists"

const known: [BuiltinToolNameEnum, string, string][] = [
    ["web_search", "Web search", "The provider searches the web for it."],
    ["web_fetch", "Web fetch", "The provider reads web pages for it."],
]

/** The tools the provider runs for the model, each with what 1,000 calls cost on top of the tokens. */
export function BuiltinTools({
    tools,
    onChange,
}: {
    tools: BuiltinTool[]
    onChange: (next: BuiltinTool[]) => void
}) {
    const find = (name: BuiltinToolNameEnum) => tools.find((one) => one.name === name)
    return (
        <fieldset>
            <legend>Web tools</legend>
            <small>Pilot offers the web only with a model that has them.</small>
            <Switches>
                {known.map(([name, label, about]) => (
                    <SwitchRow
                        key={name}
                        name={label}
                        about={about}
                        checked={find(name) != null}
                        onChange={(on) =>
                            onChange(
                                on
                                    ? [...tools, { name }]
                                    : tools.filter((one) => one.name !== name),
                            )
                        }
                    />
                ))}
            </Switches>
            {tools.length > 0 && (
                <div className="grid gap-3 sm:grid-cols-2">
                    {known
                        .filter(([name]) => find(name))
                        .map(([name, label]) => (
                            <label key={name}>
                                {label}, $ per 1,000 calls
                                <input
                                    type="number"
                                    min={0}
                                    step="any"
                                    placeholder="$ per 1,000 calls"
                                    value={find(name)?.pricePer1kCalls ?? ""}
                                    onChange={(event) =>
                                        onChange(
                                            tools.map((one) =>
                                                one.name === name
                                                    ? {
                                                          name,
                                                          pricePer1kCalls:
                                                              event.target.value.trim() === ""
                                                                  ? undefined
                                                                  : Number(event.target.value),
                                                      }
                                                    : one,
                                            ),
                                        )
                                    }
                                />
                                <small>Empty when the provider counts only tokens.</small>
                            </label>
                        ))}
                </div>
            )}
        </fieldset>
    )
}
