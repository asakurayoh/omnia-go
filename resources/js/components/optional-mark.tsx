import { useTranslate } from '@/lib/translate';

/** What follows the label of a field that can stay empty. */
export function OptionalMark() {
    const t = useTranslate();

    return <span className="font-normal text-muted-foreground"> {t('(optional)')}</span>;
}
