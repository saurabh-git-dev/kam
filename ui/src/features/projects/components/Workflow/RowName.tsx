import { note } from "./styles"

export function RowName({ name, about }: { name: string; about: string }) {
    return (
        <span className="min-w-0 flex-1 text-[13px]">
            <strong className="block truncate font-[550]">{name}</strong>
            <small className={note}>{about}</small>
        </span>
    )
}

export const itemCount = (n: number) => n + (n === 1 ? " item" : " items")
