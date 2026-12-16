import { Card, Input, Select } from "../ui";
import type { Sentence } from "../../hooks/useSentences";

/** Value of the "own sentence" option, typed in by the user instead of picked from the dataset. */
export const CUSTOM_SENTENCE = "custom";

/** A dataset sentence id, or the user's own sentence. */
export type SentenceSelection = number | typeof CUSTOM_SENTENCE;

interface SentenceSelectorCardProps {
  sentences: Sentence[];
  selectedSentenceId: SentenceSelection | null;
  onSentenceChange: (selection: SentenceSelection) => void;
  isExpanded: boolean;
  isLoading: boolean;
  error: string | null;
  customText: string;
  onCustomTextChange: (text: string) => void;
  customGlossesText: string;
  onCustomGlossesTextChange: (text: string) => void;
}

export function SentenceSelectorCard({
  sentences,
  selectedSentenceId,
  onSentenceChange,
  isExpanded,
  isLoading,
  error,
  customText,
  onCustomTextChange,
  customGlossesText,
  onCustomGlossesTextChange
}: SentenceSelectorCardProps) {
  const options = [
    { value: CUSTOM_SENTENCE, label: "✎ Własne zdanie" },
    ...sentences.map((sentence) => ({
      value: String(sentence.id),
      label: `${sentence.id}. ${sentence.text}`
    }))
  ];

  return (
    <div
      className={`transition-all duration-500 ease-in-out flex-shrink-0 ${
        isExpanded
          ? 'w-0 max-w-0 opacity-0 -translate-x-16 pointer-events-none m-0 overflow-hidden p-0'
          : 'w-full max-w-xs sm:max-w-sm opacity-100 translate-x-0 pb-2 pr-2 overflow-visible'
      }`}
    >
      <Card variant="flat" noPadding className="p-4 sm:p-5">
        <div className="w-[260px] sm:w-[300px] flex flex-col gap-3">
          <h2 className="text-xl sm:text-2xl font-black text-center tracking-tight text-blue-900">
            Wybierz zdanie
          </h2>

          <Select
            label="Zdanie do zamigania"
            value={selectedSentenceId !== null ? String(selectedSentenceId) : ""}
            onChange={(e) => {
              const value = e.target.value;
              onSentenceChange(value === CUSTOM_SENTENCE ? CUSTOM_SENTENCE : Number(value));
            }}
            disabled={isExpanded || isLoading}
            placeholder={
              selectedSentenceId !== null
                ? undefined
                : isLoading
                  ? "Ładowanie zdań..."
                  : "Brak dostępnych zdań"
            }
            error={error ?? undefined}
            options={options}
          />

          {selectedSentenceId === CUSTOM_SENTENCE && (
            <>
              <Input
                id="custom-sentence-text"
                label="Zdanie"
                placeholder="np. Dlaczego wczoraj nie byłeś w szkole?"
                value={customText}
                onChange={(e) => onCustomTextChange(e.target.value)}
                disabled={isExpanded}
              />
              <Input
                id="custom-sentence-glosses"
                label="Glosy (oddzielone przecinkami)"
                placeholder="np. WCZORAJ, SZKOŁA, NIE-BYŁO, DLACZEGO"
                value={customGlossesText}
                onChange={(e) => onCustomGlossesTextChange(e.target.value)}
                disabled={isExpanded}
              />
            </>
          )}
        </div>
      </Card>
    </div>
  );
}

interface SentenceBannerProps {
  selectedSentence: string;
  glossesText: string;
  isExpanded: boolean;
}

export function SentenceBanner({
  selectedSentence,
  glossesText,
  isExpanded
}: SentenceBannerProps) {
  return (
    <Card
      variant="flat"
      noPadding
      className={`w-full transition-all duration-500 ease-in-out overflow-hidden flex-shrink-0 ${
      isExpanded
        ? 'max-h-28 opacity-100 mb-2 py-2 px-4 max-w-3xl'
        : 'max-h-0 opacity-0 mb-0 py-0 px-0 pointer-events-none'
      }`}
    >
      <p className="text-lg sm:text-xl text-center font-black tracking-tight leading-tight">
        „{selectedSentence}”
      </p>
      <p className="text-base sm:text-lg text-center font-black tracking-tight text-blue-900/70 mt-1">
        „{glossesText}”
      </p>
    </Card>
  );
}
