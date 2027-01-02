import {
    Button,
    DangerZone,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogSections,
    DialogTitle,
} from "@kam/ui"
import { Clock, KeyRound, Lock, UserRound } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { personSessionsOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { dayOnly } from "../../../../shared/lib/dates"
import { can, useMe } from "../../../../shared/lib/me"
import { useEditPerson, type Person } from "../../hooks/useEditPerson"
import { fieldsOf } from "../../fieldsOf"
import { LinkToGive, RoleSelect } from "../Kit/Inputs"
import { AccountFields, Part } from "./Ask"
import { AskDeactivate, AskDelete } from "./AskPerson"
import { PersonSessions } from "./PersonSessions"
import { PersonSignIn } from "./PersonSignIn"

function about(person: Person, strong: boolean) {
    if (strong) return "This account can do things that you can’t, so you can’t change it."
    if (!person.active) return "Deactivated. They can’t sign in, and their work stays."
    const seen = person.seenAt ? "Active " + dayOnly(person.seenAt) : "Hasn’t signed in yet"
    return "Created " + dayOnly(person.createdAt) + " · " + seen
}

export function EditPerson({
    person,
    others,
    onClose,
}: {
    person: Person
    others: Person[]
    onClose: () => void
}) {
    const me = useMe()
    const edit = useEditPerson(person, onClose)
    const { strong, asking } = edit
    const [tab, setTab] = useState("details")
    const signIn = !strong && person.active
    const sessions = useQuery({ ...personSessionsOptions(person.id), enabled: signIn })
    const sections = [
        { id: "details", label: "Details", icon: <UserRound /> },
        { id: "access", label: "Access", icon: <Lock /> },
        ...(signIn
            ? [
                  { id: "sign-in", label: "Sign-in", icon: <KeyRound /> },
                  {
                      id: "sessions",
                      label: "Sessions" + (sessions.data ? " · " + sessions.data.length : ""),
                      icon: <Clock />,
                  },
              ]
            : []),
    ]
    const last = tab === sections[sections.length - 1].id
    const deactivate = signIn && !edit.self
    const remove = !strong && !person.active && can(me.data, "people.delete")
    return (
        <>
            <DialogHeader>
                <DialogTitle>{person.name}</DialogTitle>
                <DialogDescription>{about(person, strong)}</DialogDescription>
            </DialogHeader>
            <DialogSections
                label={"Parts of " + person.name}
                sections={sections}
                value={tab}
                onValueChange={setTab}
            >
                <div className="grid gap-4">
                    <ErrorText error={edit.error} />
                    {edit.said && !edit.error && (
                        <p role="status" className="text-sm text-ink-faint">
                            {edit.said}
                        </p>
                    )}
                    {edit.link && <LinkToGive link={edit.link} who={person.name} />}
                    {tab === "details" && (
                        <Part
                            title="Details"
                            description="Their name and the addresses they sign in with."
                        >
                            <form
                                id={"person-" + person.id}
                                onSubmit={(event) => {
                                    const { name, email, username } = fieldsOf(event)
                                    edit.saveDetails({ name, email, username })
                                }}
                            >
                                <fieldset
                                    disabled={strong}
                                    className="m-0 grid gap-4 border-0! p-0!"
                                >
                                    <AccountFields person={person} />
                                </fieldset>
                            </form>
                        </Part>
                    )}
                    {tab === "access" && (
                        <Part
                            title="Access"
                            description="Their role says what they can see and do."
                        >
                            <label>
                                Role
                                <RoleSelect
                                    root
                                    label="Role"
                                    value={person.role}
                                    none="No access"
                                    disabled={edit.busy || strong}
                                    onChange={edit.giveRole}
                                />
                                {person.fromProvider && (
                                    <small className="mt-1 block">
                                        Given by a sign-in provider
                                    </small>
                                )}
                            </label>
                            {person.providers.some((one) => one.syncs) &&
                                person.role !== "root" && (
                                    <p className="text-xs text-warn">
                                        {person.providers
                                            .filter((one) => one.syncs)
                                            .map((one) => one.name)
                                            .join(", ")}{" "}
                                        syncs roles, so a change here may be replaced at their next
                                        sign-in.
                                    </p>
                                )}
                            {!strong && !person.active && (
                                <div className="flex flex-wrap items-center gap-3">
                                    <p className="min-w-0 flex-1 text-sm text-ink-soft">
                                        Activate them to let them sign in again.
                                    </p>
                                    <Button
                                        type="button"
                                        variant="secondary"
                                        disabled={edit.busy}
                                        onClick={edit.activate}
                                    >
                                        Activate
                                    </Button>
                                </div>
                            )}
                        </Part>
                    )}
                    {signIn && tab === "sign-in" && <PersonSignIn person={person} edit={edit} />}
                    {signIn && tab === "sessions" && (
                        <PersonSessions person={person} busy={edit.busy} onSignOut={edit.signOut} />
                    )}
                    {last && asking === "deactivate" && (
                        <AskDeactivate person={person} others={others} edit={edit} />
                    )}
                    {last && asking === "delete" && <AskDelete person={person} edit={edit} />}
                    {last && !asking && (deactivate || remove) && (
                        <DangerZone>
                            <div className="flex flex-wrap items-center gap-3">
                                <p className="min-w-0 flex-1 text-sm text-ink-soft">
                                    {deactivate
                                        ? "They can’t sign in any more, and their work stays."
                                        : "Their account goes for good. Their name and what they wrote stay."}
                                </p>
                                <Button
                                    type="button"
                                    variant="danger"
                                    disabled={edit.busy}
                                    onClick={() =>
                                        edit.setAsking(deactivate ? "deactivate" : "delete")
                                    }
                                >
                                    {deactivate ? "Deactivate…" : "Delete…"}
                                </Button>
                            </div>
                        </DangerZone>
                    )}
                </div>
            </DialogSections>
            <DialogFooter>
                <Button variant="secondary" onClick={onClose}>
                    Cancel
                </Button>
                {!strong && (
                    // Only the details wait for Save; the other sections save each change at once.
                    <Button
                        type="submit"
                        form={"person-" + person.id}
                        disabled={edit.busy || tab !== "details"}
                    >
                        Save
                    </Button>
                )}
            </DialogFooter>
        </>
    )
}
