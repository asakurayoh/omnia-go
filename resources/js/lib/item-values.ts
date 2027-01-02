import type { FieldKind } from '@/components/type-editor/draft';
import type { Language } from '@/lib/translate';

/** The value of a field as people write it: French puts a comma before the decimals of a number. */
export function writtenValue(kind: FieldKind, value: string, language: Language) {
    return kind === 'number' && language === 'fr' ? value.replace('.', ',') : value;
}
