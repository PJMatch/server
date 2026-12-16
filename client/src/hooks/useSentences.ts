import { useEffect, useState } from "react";
import api from "../services/api";

export interface Sentence {
  id: number;
  text: string;
  glosses: string[];
  glosses_lemma: string[];
}

/** Loads the sentence <-> gloss order dataset from the server (GET /sentences). */
export function useSentences() {
  const [sentences, setSentences] = useState<Sentence[]>([]);
  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;

    api
      .get<Sentence[]>("/sentences")
      .then((res) => {
        if (!cancelled) setSentences(res.data);
      })
      .catch((err: unknown) => {
        console.error("Błąd podczas pobierania zdań:", err);
        if (!cancelled) setError("Nie udało się pobrać listy zdań.");
      })
      .finally(() => {
        if (!cancelled) setIsLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, []);

  return { sentences, isLoading, error };
}
