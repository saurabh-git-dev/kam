import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Tabs,
    TabsContent,
    TabsList,
    TabsTrigger,
} from "@kam/ui"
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
import { roleRow } from "./PersonForm"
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
    const tabs = [
        ["details", "Details"],
        ["access", "Access"],
        ...(signIn
            ? [
                  ["sign-in", "Sign-in"],
                  ["sessions", "Sessions" + (sessions.data ? " · " + sessions.data.length : "")],
              ]
            : []),
    ]
    return (
        <>
            <DialogHeader>
                <DialogTitle>{person.name}</DialogTitle>
                <DialogDescription>{about(person, strong)}</DialogDescription>
            </DialogHeader>
            <DialogBody>
                <ErrorText error={edit.error} />
                {edit.said && !edit.error && (
                    <p role="status" className="text-sm text-ink-faint">
                        {edit.said}
                    </p>
                )}
                {edit.link && <LinkToGive link={edit.link} who={person.name} />}

                <Tabs
                    className="min-w-0"
                    value={tab}
                    onValueChange={(value) => setTab(String(value))}
                >
                    <TabsList
                        variant="line"
                        aria-label={"Parts of " + person.name}
                        className="w-full justify-start overflow-x-auto border-b border-line"
                    >
                        {tabs.map(([value, label]) => (
                            <TabsTrigger key={value} value={value} className="flex-none px-3">
                                {label}
                            </TabsTrigger>
                        ))}
                    </TabsList>
                    {/* One height for every tab, so the dialog doesn't jump while switching. */}
                    <div className="min-h-64 pt-3">
                        <TabsContent value="details">
                            <Part title="Details">
                                <form
                                    id={"person-" + person.id}
                                    onSubmit={(event) => {
                                        const { name, email, username } = fieldsOf(event)
                                        edit.saveDetails({ name, email, username })
                                    }}
                                >
                                    <fieldset
                                        disabled={strong}
                                        className="m-0 grid gap-2 border-0! p-0!"
                                    >
                                        <AccountFields person={person} />
                                    </fieldset>
                                </form>
                            </Part>
                        </TabsContent>
                        <TabsContent value="access">
                            <Part title="Access">
                                <div className={roleRow}>
                                    <span>
                                        Role
                                        <small className="block">
                                            {person.fromProvider
                                                ? "Given by a sign-in provider"
                                                : "What they can see and do"}
                                        </small>
                                    </span>
                                    <RoleSelect
                                        root
                                        label="Role"
                                        value={person.role}
                                        none="No access"
                                        disabled={edit.busy || strong}
                                        onChange={edit.giveRole}
                                    />
                                </div>
                                {person.providers.some((one) => one.syncs) &&
                                    person.role !== "root" && (
                                        <p className="text-xs text-amber-600 dark:text-amber-400">
                                            {person.providers
                                                .filter((one) => one.syncs)
                                                .map((one) => one.name)
                                                .join(", ")}{" "}
                                            syncs roles, so a change here may be replaced at their
                                            next sign-in.
                                        </p>
                                    )}
                            </Part>
                        </TabsContent>
                        {signIn && (
                            <>
                                <TabsContent value="sign-in">
                                    <PersonSignIn person={person} edit={edit} />
                                </TabsContent>
                                <TabsContent value="sessions">
                                    <PersonSessions person={person} busy={edit.busy} />
                                </TabsContent>
                            </>
                        )}
                    </div>
                </Tabs>

                {asking === "deactivate" && (
                    <AskDeactivate person={person} others={others} edit={edit} />
                )}
                {asking === "delete" && <AskDelete person={person} edit={edit} />}
            </DialogBody>
            <DialogFooter>
                {signIn && !asking && (
                    <span className="mr-auto flex flex-wrap gap-2">
                        {!edit.self && (
                            <Button
                                type="button"
                                variant="destructive"
                                disabled={edit.busy}
                                onClick={() => edit.setAsking("deactivate")}
                            >
                                Deactivate…
                            </Button>
                        )}
                        {(tab === "sign-in" || tab === "sessions") && (
                            <Button
                                type="button"
                                variant="outline"
                                disabled={edit.busy}
                                onClick={edit.signOut}
                            >
                                Sign out everywhere
                            </Button>
                        )}
                    </span>
                )}
                {!strong && !asking && !person.active && (
                    <span className="mr-auto flex gap-2">
                        <Button
                            type="button"
                            variant="outline"
                            disabled={edit.busy}
                            onClick={edit.activate}
                        >
                            Activate
                        </Button>
                        {can(me.data, "people.delete") && (
                            <Button
                                type="button"
                                variant="destructive"
                                disabled={edit.busy}
                                onClick={() => edit.setAsking("delete")}
                            >
                                Delete…
                            </Button>
                        )}
                    </span>
                )}
                {tab === "details" && !strong && (
                    <Button
                        type="submit"
                        variant="outline"
                        form={"person-" + person.id}
                        disabled={edit.busy}
                    >
                        Save
                    </Button>
                )}
                <Button onClick={onClose}>Close</Button>
            </DialogFooter>
        </>
    )
}
