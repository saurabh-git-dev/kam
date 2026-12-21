import { createContext, useContext } from "react"
import type { BoardPage } from "./useBoardPage"

export const BoardContext = createContext<BoardPage | null>(null)

export function useBoard(): BoardPage {
    const board = useContext(BoardContext)
    if (!board) throw new Error("useBoard is used outside the project board")
    return board
}
