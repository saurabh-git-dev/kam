import type { RolesRow } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { listRolesOptions } from "../../../shared/api/hooks/settings"

export type Role = RolesRow

export const useRoles = () => useQuery(listRolesOptions())

export const roleName = (roles: Role[] | undefined, id: string) =>
    roles?.find((one) => one.kind === "instance" && one.id === id)?.name ?? id
