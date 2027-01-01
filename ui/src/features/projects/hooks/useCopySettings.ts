import type { CreateProjectInput, CreateProjectInputPartsEnum } from "@kam/api"
import { useState } from "react"
import { usePilotStatus } from "../../pilot/usePilotStatus"
import { useProjects } from "../useProjects"

type Part = CreateProjectInputPartsEnum

const allParts: { id: Part; name: string }[] = [
    { id: "statuses", name: "Statuses" },
    { id: "labels", name: "Labels" },
    { id: "fields", name: "Fields" },
    { id: "templates", name: "Templates" },
    { id: "blockedRule", name: "Blocked-work rule" },
    { id: "pilot", name: "Pilot access" },
    { id: "members", name: "Members" },
]

/** The project whose settings a new one starts with, and which of them. */
export function useCopySettings(workspace: string) {
    const managed = useProjects(workspace).data?.filter((one) => one.canArchive) ?? []
    const [sourceKey, setSourceKey] = useState("")
    const [left, setLeft] = useState<Part[]>(["members"])
    const source = managed.find((one) => one.key === sourceKey)
    const pilot = usePilotStatus(workspace, !!source).data
    // Nobody can change Pilot's access in an archived project, but whoever manages it may still copy it. Until the
    // status is known the part stays, so that an access turned off is not left behind unseen.
    const canCopyPilot =
        !pilot ||
        !!source?.archivedAt ||
        pilot.projects.some((one) => one.key === sourceKey && one.canManage)
    const parts = allParts.filter((one) => one.id !== "pilot" || canCopyPilot)
    const copied = parts.map((one) => one.id).filter((id) => !left.includes(id))
    // Without parts kam would copy all of them, so a source with none ticked is not sent.
    const fields: Pick<CreateProjectInput, "copyFrom" | "parts"> =
        source && copied.length ? { copyFrom: source.key, parts: copied } : {}
    return {
        managed,
        source,
        parts,
        copied,
        fields,
        choose: setSourceKey,
        setCopied: (id: Part, on: boolean) =>
            setLeft((before) => (on ? before.filter((one) => one !== id) : [...before, id])),
    }
}

export type CopySettings = ReturnType<typeof useCopySettings>
