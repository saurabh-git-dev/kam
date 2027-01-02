import { useState } from "react"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Monitor, Moon, Sun } from "@kam/ui/icons"
import { ErrorText } from "../shared/components/ErrorText"
import { usePreferencesQuery, useSavePreferences } from "../shared/api/hooks/preferences"
import { chooseTheme, themeChoice, type ThemeChoice } from "../shared/lib/theme"
import { navLink } from "./ProjectEntry"

const choices = [
    ["light", "Light", Sun],
    ["dark", "Dark", Moon],
    ["system", "System", Monitor],
] as const

export function ThemeMenu() {
    const [picked, setPicked] = useState<ThemeChoice>()
    const saved = usePreferencesQuery().data?.preferences.appearance?.theme
    const choice = picked ?? saved ?? themeChoice()
    const save = useSavePreferences()
    const [, name, Icon] = choices.find(([value]) => value === choice)!
    return (
        <>
            <ErrorText error={save.error} />
            <DropdownMenu>
                <DropdownMenuTrigger
                    render={<button className={navLink} aria-label={"Theme: " + name} />}
                >
                    <Icon size={16} />
                    Theme: {name}
                </DropdownMenuTrigger>
                <DropdownMenuContent side="top" align="start" className="w-auto min-w-40">
                    <DropdownMenuRadioGroup
                        value={choice}
                        onValueChange={(value) => {
                            chooseTheme(value as ThemeChoice)
                            setPicked(value as ThemeChoice)
                            save.mutate({ appearance: { theme: value as ThemeChoice } })
                        }}
                    >
                        {choices.map(([value, label, ChoiceIcon]) => (
                            <DropdownMenuRadioItem key={value} value={value}>
                                <ChoiceIcon size={15} />
                                {label}
                            </DropdownMenuRadioItem>
                        ))}
                    </DropdownMenuRadioGroup>
                </DropdownMenuContent>
            </DropdownMenu>
        </>
    )
}
