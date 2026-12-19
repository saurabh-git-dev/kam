import { createContext, useContext } from "react"
import type { BoardPage } from "./useBoardPage"

/** The board's state for its sections, so each takes what it needs instead of a long list of props. */
export const BoardContext = createContext<BoardPage | null>(null)

export function useBoard(): BoardPage {
    const board = useContext(BoardContext)
    if (!board) throw new Error("useBoard is used outside the project board")
    return board
}
