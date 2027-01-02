import { Button, Switch } from "@kam/ui"
import { KeyRound, Link2Off, Smartphone } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { signInMark } from "../../../../providers/registry"
import { signInOptionsOptions } from "../../../../shared/api/hooks/auth"
import type { Person, PersonEdit } from "../../hooks/useEditPerson"
import { IconAction, List, Row, RowText } from "../Kit/Lists"
import { Part } from "./Ask"

export function PersonSignIn({ person, edit }: { person: Person; edit: PersonEdit }) {
    const providerOnly = !person.passwordAllowed
    const canEmail = useQuery(signInOptionsOptions()).data?.reset
    const password = () => {
        if (providerOnly) return "Disabled"
        return person.hasPassword ? "Set" : "Not set yet"
    }
    return (
        <Part
            title="Sign-in"
            description="The accounts they sign in with, and their password."
            action={
                person.twoStep && (
                    <IconAction
                        label="Reset two-step"
                        disabled={edit.busy}
                        onClick={edit.resetTwoStep}
                    >
                        <Smartphone size={15} />
                    </IconAction>
                )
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
                    {!providerOnly && canEmail && (
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={edit.busy}
                            title={"Send the link to " + person.email}
                            onClick={edit.emailLink}
                        >
                            Email link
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
