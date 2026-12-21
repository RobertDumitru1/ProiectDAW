import { useEffect } from 'react'

// Titlul din fila browserului.
export function useTitle(title) {
  useEffect(() => {
    document.title = title ? `${title} | StudyHub` : 'StudyHub'
  }, [title])
}
