import { Send, Sparkles } from "lucide-react";
import type { FormEvent } from "react";
import { useI18n, type TranslationKey } from "../../i18n";
import type { AiRecommendationPayload } from "../../services/aiService";
import { MoodSelector } from "./MoodSelector";

type ContentType = NonNullable<AiRecommendationPayload["contentType"]>;

type AiPromptBoxProps = {
  context: string;
  mood: string;
  maxDuration?: number;
  contentType: ContentType;
  disabled?: boolean;
  isLoading?: boolean;
  onContextChange: (value: string) => void;
  onMoodChange: (value: string) => void;
  onMaxDurationChange: (value?: number) => void;
  onContentTypeChange: (value: ContentType) => void;
  onSubmit: () => void;
};

const quickMoodKeys = [
  "ai.mood.tired",
  "ai.mood.short",
  "ai.mood.dinner",
  "ai.mood.partner",
  "ai.mood.noThinking",
  "ai.mood.surprise",
  "ai.mood.intense",
  "ai.mood.quickShow"
] satisfies TranslationKey[];

const durations = [30, 60, 90, 120];
const contentTypes: Array<{ labelKey: TranslationKey; value: ContentType }> = [
  { labelKey: "ai.content.movie", value: "movie" },
  { labelKey: "ai.content.show", value: "show" },
  { labelKey: "ai.content.any", value: "any" }
];

export function AiPromptBox({
  context,
  mood,
  maxDuration,
  contentType,
  disabled = false,
  isLoading = false,
  onContextChange,
  onMoodChange,
  onMaxDurationChange,
  onContentTypeChange,
  onSubmit
}: AiPromptBoxProps) {
  const { t } = useI18n();
  const quickMoods = quickMoodKeys.map((key) => t(key));

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onSubmit();
  }

  return (
    <form onSubmit={handleSubmit} className="rounded-lg border border-slate-800 bg-slate-950/80 p-4 shadow-2xl shadow-black/30 md:p-5">
      <label className="block">
        <span className="sr-only">{t("ai.promptLabel")}</span>
        <textarea
          className="min-h-32 w-full resize-none rounded-lg border border-slate-700 bg-slate-900/90 px-4 py-4 text-base leading-7 text-white outline-none transition placeholder:text-slate-500 focus:border-cyan-300 focus:ring-2 focus:ring-cyan-300/20"
          value={context}
          onChange={(event) => onContextChange(event.target.value)}
          placeholder={t("ai.promptPlaceholder")}
          disabled={disabled || isLoading}
        />
      </label>

      <div className="mt-4 space-y-4">
        <MoodSelector value={mood} options={quickMoods} disabled={disabled || isLoading} onChange={onMoodChange} />

        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex flex-wrap gap-2">
            {durations.map((duration) => {
              const selected = maxDuration === duration;

              return (
                <button
                  key={duration}
                  type="button"
                  onClick={() => onMaxDurationChange(selected ? undefined : duration)}
                  disabled={disabled || isLoading}
                  className={`rounded-lg border px-3 py-2 text-sm font-medium transition ${
                    selected
                      ? "border-cyan-300 bg-cyan-300 text-slate-950"
                      : "border-slate-700 bg-slate-900/70 text-slate-300 hover:border-slate-500"
                  }`}
                >
                  {duration} min
                </button>
              );
            })}
          </div>

          <div className="inline-flex w-full rounded-lg border border-slate-700 bg-slate-900/70 p-1 sm:w-auto">
            {contentTypes.map((item) => {
              const selected = contentType === item.value;

              return (
                <button
                  key={item.value}
                  type="button"
                  onClick={() => onContentTypeChange(item.value)}
                  disabled={disabled || isLoading}
                  className={`min-h-9 flex-1 rounded-md px-3 text-sm font-semibold transition sm:flex-none ${
                    selected ? "bg-slate-100 text-slate-950" : "text-slate-400 hover:text-slate-100"
                  }`}
                >
                  {t(item.labelKey)}
                </button>
              );
            })}
          </div>
        </div>
      </div>

      <div className="mt-5 flex justify-end">
        <button className="primary-button" type="submit" disabled={disabled || isLoading}>
          {isLoading ? <Sparkles className="h-4 w-4 animate-pulse" /> : <Send className="h-4 w-4" />}
          {isLoading ? t("ai.thinking") : t("ai.ask")}
        </button>
      </div>
    </form>
  );
}
