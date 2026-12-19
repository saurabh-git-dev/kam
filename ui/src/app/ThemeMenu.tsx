import { useState } from "react"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Monitor, Moon, Sun } from "@kam/ui/icons"
import { chooseTheme, themeChoice, type ThemeChoice } from "../shared/lib/theme"
import { navLink } from "./ProjectEntry"

const choices = [
    ["light", "Light", Sun],
    ["dark", "Dark", Moon],
    ["system", "System", Monitor],
] as const

/** The theme in the side bar: light, dark, or the device's own. */
export function ThemeMenu() {
    const [choice, setChoice] = useState(themeChoice)
    const [, name, Icon] = choices.find(([value]) => value === choice)!
    return (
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
                        setChoice(value as ThemeChoice)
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
    )
}
