import { useEffect, useState } from "react"
import {
    AlertDialog,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogHeader,
    AlertDialogTitle,
    Button,
} from "@kam/ui"

import { setShow, type Question } from "../lib/confirm"

/** The question itself. It is on every page once. */
export function ConfirmDialog() {
    const [open, setOpen] = useState<{
        question: Question
        go: () => unknown
        inside?: HTMLElement
    }>()
    useEffect(() => {
        // A full-screen window, such as the one for drawings, covers everything outside it.
        setShow((question, go) =>
            setOpen({
                question,
                go,
                inside: [...document.querySelectorAll<HTMLElement>("dialog:modal")].at(-1),
            }),
        )
        return () => setShow(undefined)
    }, [])
    if (!open) return null
    const { question, go, inside } = open
    const back = () => {
        setOpen(undefined)
        question.stay?.()
    }
    return (
        <AlertDialog open container={inside} onOpenChange={(stays) => !stays && back()}>
            <AlertDialogContent className="z-120 sm:max-w-md" overlayClassName="z-110">
                <AlertDialogHeader>
                    <AlertDialogTitle>{question.title}</AlertDialogTitle>
                    <AlertDialogDescription className={question.about ? undefined : "sr-only"}>
                        {question.about ?? "Choose " + question.action + " to go on, or Cancel."}
                    </AlertDialogDescription>
                </AlertDialogHeader>
                {question.list && (
                    <ul className="list-disc ps-5 text-sm">
                        {question.list.map((name, i) => (
                            <li key={i} className="break-all">
                                {name}
                            </li>
                        ))}
                    </ul>
                )}
                <footer className="flex flex-wrap justify-end gap-2">
                    <Button autoFocus variant="outline" onClick={back}>
                        {question.cancel ?? "Cancel"}
                    </Button>
                    {question.other && (
                        <Button
                            variant="outline"
                            onClick={() => {
                                setOpen(undefined)
                                question.other?.go()
                            }}
                        >
                            {question.other.action}
                        </Button>
                    )}
                    <Button
                        variant={question.danger ? "destructive" : "default"}
                        onClick={() => {
                            setOpen(undefined)
                            go()
                        }}
                    >
                        {question.action}
                    </Button>
                </footer>
            </AlertDialogContent>
        </AlertDialog>
    )
}
