import { useState } from "react";
import { NotesContainer, LeftPanelContainer } from "./Notes.styled"
import { useAppState } from "@components/contexts/AppStateContext";
import { AuxiliaryPanel } from "@components/NoteAuxiliaryPanel/NoteAuxiliaryPanel";
import { NoteList } from "@components/NoteList/NoteList";
import { Note } from "@components/Note/Note";
import { EmptyNoteContainer } from "@components/Note/Note.styled";
import { NewNoteModal } from "@components/Note/NewNoteModal";

export const Notes = () => {
    const { state } = useAppState()
    const [isOpenNewNote, setIsOpenNewNote] = useState(false);

    return (
        <NotesContainer>
            <LeftPanelContainer>
                <AuxiliaryPanel onAddButtonClick={() => setIsOpenNewNote(true)} />
                <NoteList />
            </LeftPanelContainer>
            {state.selectedId ? <Note key={state.selectedId} id={state.selectedId} /> : <EmptyNoteContainer>Select note</EmptyNoteContainer>}
            {isOpenNewNote && <NewNoteModal onClosed={() => setIsOpenNewNote(false)} />}
        </NotesContainer>
    )
}
