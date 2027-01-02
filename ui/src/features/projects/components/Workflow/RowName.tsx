import { note } from "./styles"

/** A row's name on one line, with what is known about it, such as its count, after it. */
export function RowName({ name, about }: { name: string; about: string }) {
    return (
        <span className="flex min-w-0 flex-1 items-baseline gap-2 text-[13px]">
            <strong className="min-w-0 truncate font-[550]">{name}</strong>
            <small className={note + " shrink-0"}>{about}</small>
        </span>
    )
}

export const itemCount = (n: number) => n + (n === 1 ? " item" : " items")
