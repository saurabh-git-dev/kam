import type { ListedPerson } from "@kam/api"
import { useState } from "react"
import type { UseMutationResult } from "@tanstack/react-query"
import {
    activatePersonOptions,
    allowPasswordOptions,
    changePersonOptions,
    deactivatePersonOptions,
    deletePersonOptions,
    emailPasswordLinkOptions,
    personPasswordLinkOptions,
    resetTwoStepOptions,
    setPersonRoleOptions,
    signOutPersonOptions,
    unlinkPersonProviderOptions,
} from "../../../shared/api/hooks/settings"
import { confirm } from "../../../shared/lib/confirm"
import { covers, useMe } from "../../../shared/lib/me"
import { count } from "../count"
import { useRoles } from "./useRoles"
import { useChangeGroup, useSettingsChange } from "./useSettingsChange"

export type Person = ListedPerson

export function useEditPerson(person: Person, onClose: () => void) {
    const me = useMe()
    const roles = useRoles()
    const [link, setLink] = useState("")
    const [said, setSaid] = useState("")
    const [asking, setAsking] = useState<"deactivate" | "delete" | null>(null)
    const details = useSettingsChange(changePersonOptions())
    const setRole = useSettingsChange(setPersonRoleOptions())
    const allow = useSettingsChange(allowPasswordOptions())
    const unlinkProvider = useSettingsChange(unlinkPersonProviderOptions())
    const resetTwoStep = useSettingsChange(resetTwoStepOptions())
    const signOut = useSettingsChange(signOutPersonOptions())
    const passwordLink = useSettingsChange(personPasswordLinkOptions())
    const emailLink = useSettingsChange(emailPasswordLinkOptions())
    const deactivate = useSettingsChange(deactivatePersonOptions())
    const activate = useSettingsChange(activatePersonOptions())
    const change = useChangeGroup([
        details,
        setRole,
        allow,
        unlinkProvider,
        resetTwoStep,
        signOut,
        passwordLink,
        emailLink,
        deactivate,
        activate,
    ])
    // The list can show the person as deleted before this is done, so closing cannot wait for this window.
    const remove = useSettingsChange(deletePersonOptions(), onClose)
    const strong = !covers(
        me.data,
        roles.data?.find((one) => one.kind === "instance" && one.id === person.role)?.permissions ??
            [],
    )
    const run = <T, V>(
        one: UseMutationResult<T, Error, V>,
        variables: V,
        done: string,
        after?: (answer: T) => void,
    ) => {
        setSaid("")
        change.run(one, variables, {
            onSuccess: (answer) => {
                setSaid(done)
                setAsking(null)
                after?.(answer)
            },
        })
    }
    const id = person.id
    const linkRules =
        "It works once, for 24 hours, and ends any earlier link." +
        (person.hasPassword ? " Their password stays until they choose a new one." : "")
    return {
        strong,
        self: me.data?.id === id,
        link,
        said,
        asking,
        setAsking,
        busy: change.isPending,
        error: change.error ?? remove.error,
        saveDetails: (body: { name: string; email: string; username: string }) =>
            run(details, { person: id, body }, "Saved."),
        giveRole: (role: string) => run(setRole, { person: id, role }, "Saved."),
        unlink: (one: Person["providers"][number]) =>
            confirm(
                {
                    title: "Unlink " + one.name + " from " + person.name + "?",
                    about:
                        person.hasPassword || person.providers.length > 1
                            ? "They can’t sign in with it any more. Their role stays."
                            : "It is their only way to sign in. Turn on password sign-in and send them a password link first, or they can’t get in.",
                    action: "Unlink",
                    danger: true,
                },
                () =>
                    run(
                        unlinkProvider,
                        { person: id, provider: one.id },
                        "Unlinked " + one.name + ".",
                    ),
            ),
        setPassword: (on: boolean) =>
            on
                ? run(
                      allow,
                      { person: id, allowed: true },
                      "Password sign-in is on. Send them a password link.",
                  )
                : confirm(
                      {
                          title: "Turn off password sign-in for " + person.name + "?",
                          about: "They sign in through their providers only. Their password stops working and is removed, and open password links stop working.",
                          action: "Turn off",
                          danger: true,
                      },
                      () =>
                          run(
                              allow,
                              { person: id, allowed: false },
                              "They sign in through their providers only now.",
                          ),
                  ),
        resetTwoStep: () =>
            confirm(
                {
                    title: "Reset two-step sign-in for " + person.name + "?",
                    about: "Do this only when you are sure who is asking. Their password alone is then enough.",
                    action: "Reset",
                    danger: true,
                },
                () => run(resetTwoStep, id, "Two-step sign-in was reset."),
            ),
        signOut: () => run(signOut, id, "Signed out everywhere."),
        passwordLink: () =>
            confirm(
                {
                    title:
                        (person.hasPassword
                            ? "Make a reset link for "
                            : "Make a password link for ") +
                        person.name +
                        "?",
                    about: "You get a link to give them. " + linkRules,
                    action: "Make link",
                },
                () => run(passwordLink, id, "", (answer) => setLink(answer.link)),
            ),
        emailLink: () =>
            confirm(
                {
                    title: "Email a password link to " + person.name + "?",
                    about: "It goes to " + person.email + ". " + linkRules,
                    action: "Send email",
                },
                () =>
                    // It ends the link shown before.
                    run(emailLink, id, "Emailed a password link to " + person.email + ".", () =>
                        setLink(""),
                    ),
            ),
        deactivate: (handTo: string) =>
            run(
                deactivate,
                { person: id, body: handTo ? { handTo } : {} },
                "Deactivated.",
                (answer) => {
                    if (handTo)
                        setSaid(
                            "Deactivated. " +
                                count(answer?.moved ?? 0, "item was", "items were") +
                                " handed over.",
                        )
                },
            ),
        activate: () => run(activate, id, "Activated."),
        remove,
    }
}

export type PersonEdit = ReturnType<typeof useEditPerson>
