import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { Plus, UserRound } from "@kam/ui/icons"
import { useState, type FormEvent } from "react"
import { projectKeys, setMemberOptions } from "../../../../shared/api/hooks/projects"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Badge, Faces } from "../../../../shared/components/People"
import { ItemPicker, personOption } from "../../../items/components/Pickers/ItemPicker"
import { RolePicker } from "./RolePicker"

export type Candidate = { id: string; email: string; name: string; bot: boolean; machine: boolean }

/** The button in the header of Members, and the dialog it opens to add someone to the project. */
export function AddMember({
    workspace,
    projectKey,
    others,
    roles,
}: {
    workspace: string
    projectKey: string
    others: Candidate[]
    roles: { id: string; name: string }[]
}) {
    const [open, setOpen] = useState(false)
    const [adding, setAdding] = useState({ email: "", role: "member" })
    const set = useAction(setMemberOptions(projectKey), [
        projectKeys.members(workspace, projectKey),
    ])
    const person = others.find((one) => one.email === adding.email)
    const show = (next: boolean) => {
        setOpen(next)
        setAdding({ email: "", role: "member" })
        set.reset()
    }
    const submit = (event: FormEvent) => {
        event.preventDefault()
        set.mutate(adding, { onSuccess: () => show(false) })
    }
    return (
        <>
            <Button variant="secondary" onClick={() => show(true)}>
                <Plus />
                Add member
            </Button>
            <Dialog open={open} onOpenChange={show}>
                <DialogContent size="sm">
                    <DialogHeader>
                        <DialogTitle>Add a member</DialogTitle>
                    </DialogHeader>
                    <form className="contents" aria-label="Add a member" onSubmit={submit}>
                        <DialogBody>
                            <div className="grid gap-1.5 text-sm">
                                <ItemPicker
                                    title="Person"
                                    name="person"
                                    fieldId="member-person"
                                    search
                                    options={others.map((one) => ({
                                        id: one.email,
                                        text: one.name,
                                        keywords: one.email,
                                        selected: one.email === adding.email,
                                        icon: personOption(one, false).icon,
                                        hint:
                                            one.bot || one.machine ? (
                                                <Badge>{one.bot ? "Bot" : "Machine"}</Badge>
                                            ) : (
                                                one.email
                                            ),
                                    }))}
                                    onChoose={(email) => {
                                        const bot = others.some(
                                            (one) => one.email === email && one.bot,
                                        )
                                        setAdding({ email, role: bot ? "bot" : adding.role })
                                    }}
                                    busy={set.isPending}
                                    disabled={set.isPending}
                                >
                                    {person ? <Faces people={[person]} /> : <UserRound size={14} />}
                                    <span className={person ? "truncate" : "text-ink-faint"}>
                                        {person?.name ?? "Choose a person"}
                                    </span>
                                </ItemPicker>
                            </div>
                            <div className="grid gap-1.5 text-sm">
                                <RolePicker
                                    title="Role"
                                    fieldId="member-role"
                                    roles={roles}
                                    value={adding.role}
                                    onChoose={(role) => setAdding({ ...adding, role })}
                                    busy={set.isPending}
                                />
                            </div>
                            <ErrorText error={set.error} />
                        </DialogBody>
                        <DialogFooter>
                            <Button variant="outline" type="button" onClick={() => show(false)}>
                                Cancel
                            </Button>
                            <Button type="submit" disabled={!person || set.isPending}>
                                Add to project
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>
        </>
    )
}
