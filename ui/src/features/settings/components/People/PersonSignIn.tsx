import { Button, Switch } from "@kam/ui"
import { KeyRound, Link2Off, LogOut, Smartphone } from "@kam/ui/icons"
import { signInMark } from "../../../../providers/registry"
import type { Person, PersonEdit } from "../../hooks/useEditPerson"
import { IconAction, List, Row, RowText } from "../Kit/Lists"
import { Part } from "./Ask"

/** How someone signs in: their providers and their password, with the actions on them. */
export function PersonSignIn({ person, edit }: { person: Person; edit: PersonEdit }) {
    const providerOnly = !person.passwordAllowed
    const password = () => {
        if (providerOnly) return "Disabled"
        return person.hasPassword ? "Set" : "Not set yet"
    }
    return (
        <Part
            title="Sign-in"
            action={
                <span className="flex gap-1">
                    {person.twoStep && (
                        <IconAction
                            label="Reset two-step"
                            disabled={edit.busy}
                            onClick={edit.resetTwoStep}
                        >
                            <Smartphone size={15} />
                        </IconAction>
                    )}
                    <IconAction
                        label="Sign out everywhere"
                        disabled={edit.busy}
                        onClick={edit.signOut}
                    >
                        <LogOut size={15} />
                    </IconAction>
                </span>
            }
        >
            <List label="Ways to sign in">
                {person.providers.map((one) => {
                    const Mark = signInMark(one.kind)
                    return (
                        <Row key={one.id} className="py-2 max-md:flex-nowrap">
                            <Mark size={16} />
                            <RowText title={one.name} about={one.account || "Linked"} />
                            <IconAction
                                label={"Unlink " + one.name}
                                disabled={edit.busy}
                                onClick={() => edit.unlink(one)}
                            >
                                <Link2Off size={15} />
                            </IconAction>
                        </Row>
                    )
                })}
                <Row className="py-2 max-md:flex-nowrap">
                    <KeyRound size={16} />
                    <RowText title="Password" about={password()} />
                    {!providerOnly && (
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={edit.busy}
                            onClick={edit.passwordLink}
                        >
                            {person.hasPassword ? "Reset link" : "Password link"}
                        </Button>
                    )}
                    <Switch
                        aria-label="Password sign-in"
                        checked={!providerOnly}
                        disabled={edit.busy || (!providerOnly && !person.hasProvider)}
                        onCheckedChange={edit.setPassword}
                    />
                </Row>
            </List>
        </Part>
    )
}
