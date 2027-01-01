import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { segment } from '@/lib/styles';
import { type Language, languages } from '@/lib/translate';
import { cn } from '@/lib/utils';

/** The choice between the languages, side by side. */
export function LanguageControl({
    value,
    onChange,
    labelledBy,
    className,
}: {
    value: Language;
    onChange: (language: Language) => void;
    /** The ID of the label of the choice. */
    labelledBy: string;
    className?: string;
}) {
    return (
        <ToggleGroup
            aria-labelledby={labelledBy}
            spacing={0.5}
            className={cn('w-full bg-muted p-0.5', className)}
            value={[value]}
            // A click on the chosen segment empties the group, which changes nothing.
            onValueChange={([language]) => language && onChange(language as Language)}
        >
            {languages.map(({ value, label }) => (
                <ToggleGroupItem key={value} value={value} lang={value} className={segment}>
                    {label}
                </ToggleGroupItem>
            ))}
        </ToggleGroup>
    );
}
