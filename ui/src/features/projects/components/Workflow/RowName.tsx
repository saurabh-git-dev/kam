import { note } from "./styles"

/** The name of a row and a line about it, such as its group and how many items use it. */
export function RowName({ name, about }: { name: string; about: string }) {
    return (
        <span className="min-w-0 flex-1 text-[13px]">
            <strong className="block truncate font-[550]">{name}</strong>
            <small className={note}>{about}</small>
        </span>
    )
}

export const itemCount = (n: number) => n + (n === 1 ? " item" : " items")
