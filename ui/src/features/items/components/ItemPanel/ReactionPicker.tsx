import { useState } from "react"
import { Button, Input, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { SmilePlus } from "@kam/ui/icons"
import { emojiList, quickReactions } from "../../emojiList"

/** A smiley that opens the quick reactions, and More: every emoji, searched by name. */
export function ReactionPicker({
    label,
    className,
    onPick,
}: {
    label: string
    className?: string
    onPick: (emoji: string) => void
}) {
    const [open, setOpen] = useState(false)
    const [more, setMore] = useState(false)
    const [search, setSearch] = useState("")
    const words = search.trim().toLowerCase()
    const found = emojiList.filter(
        ([emoji, name]) => !words || name.includes(words) || emoji === words,
    )
    const pick = (emoji: string) => {
        onPick(emoji)
        setOpen(false)
    }
    return (
        <Popover
            open={open}
            onOpenChange={(next) => {
                setOpen(next)
                setMore(false)
                setSearch("")
            }}
        >
            <PopoverTrigger
                render={
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        title="Add reaction"
                        aria-label={label}
                        className={className}
                    />
                }
            >
                <SmilePlus size={14} />
            </PopoverTrigger>
            <PopoverContent
                align="start"
                className="z-60 w-auto max-w-80 gap-2 p-2"
                aria-label="Reactions"
            >
                <div className="flex flex-wrap items-center gap-0.5">
                    {quickReactions.map((emoji) => (
                        <EmojiButton key={emoji} emoji={emoji} onPick={pick} />
                    ))}
                    <Button
                        variant="ghost"
                        size="sm"
                        aria-expanded={more}
                        onClick={() => setMore(!more)}
                    >
                        More
                    </Button>
                </div>
                {more && (
                    <>
                        <Input
                            autoFocus
                            aria-label="Search emoji"
                            placeholder="Search emoji"
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                        />
                        <div className="grid max-h-56 grid-cols-8 gap-0.5 overflow-y-auto">
                            {found.map(([emoji, name]) => (
                                <EmojiButton key={emoji} emoji={emoji} name={name} onPick={pick} />
                            ))}
                        </div>
                        {found.length === 0 && (
                            <p className="text-xs text-muted-foreground">No emoji match.</p>
                        )}
                    </>
                )}
            </PopoverContent>
        </Popover>
    )
}

function EmojiButton({
    emoji,
    name,
    onPick,
}: {
    emoji: string
    name?: string
    onPick: (emoji: string) => void
}) {
    const words = name ?? emojiList.find(([one]) => one === emoji)?.[1] ?? emoji
    return (
        <Button
            variant="ghost"
            size="icon-sm"
            aria-label={"React with " + emoji + " " + words.split(" ")[0]}
            className="text-base"
            onClick={() => onPick(emoji)}
        >
            {emoji}
        </Button>
    )
}
