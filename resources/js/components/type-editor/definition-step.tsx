import { type KeyboardEvent, type RefObject, useState } from 'react';

import { type Draft, rename } from '@/components/type-editor/draft';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { scrollingDialog } from '@/lib/styles';
import { useLanguage, useTranslate } from '@/lib/translate';
import { typeIcon, typeIcons } from '@/lib/type-icons';
import { cn } from '@/lib/utils';

interface Props {
    draft: Draft;
    change: (change: (draft: Draft) => Draft) => void;
    nameField: RefObject<HTMLInputElement | null>;
    onEnter: (event: KeyboardEvent) => void;
}

export function DefinitionStep({ draft, change, nameField, onEnter }: Props) {
    const t = useTranslate();
    const language = useLanguage();
    const [picking, setPicking] = useState(false);
    const Icon = typeIcon(draft.icon);
    const iconName = t((typeIcons[draft.icon] ?? typeIcons.shapes).label);

    return (
        <>
            <div className="grid gap-3 sm:grid-cols-2">
                <div className="flex flex-col gap-2">
                    <Label htmlFor="type-name">{t('Type name')}</Label>
                    <Input
                        ref={nameField}
                        id="type-name"
                        autoComplete="off"
                        value={draft.name}
                        onChange={(event) => change((old) => rename(old, event.target.value, language))}
                        onKeyDown={onEnter}
                    />
                </div>
                <div className="flex flex-col gap-2">
                    <Label htmlFor="type-plural">{t('Plural')}</Label>
                    <Input
                        id="type-plural"
                        autoComplete="off"
                        value={draft.plural}
                        onChange={(event) => change((old) => ({ ...old, plural: event.target.value }))}
                        onKeyDown={onEnter}
                    />
                </div>
            </div>
            <div className="flex flex-col gap-2">
                <span className="text-sm leading-none font-medium">{t('Icon')}</span>
                <div className="flex items-center gap-3">
                    <span
                        role="img"
                        aria-label={iconName}
                        className="flex size-10 items-center justify-center rounded-lg bg-muted"
                    >
                        <Icon className="size-5" />
                    </span>
                    <Button variant="outline" onClick={() => setPicking(true)}>
                        {t('Choose an icon')}
                    </Button>
                </div>
            </div>
            {picking && (
                <Dialog open onOpenChange={setPicking}>
                    <DialogContent className={cn(scrollingDialog, 'sm:max-w-xl')}>
                        <DialogHeader>
                            <DialogTitle className="pr-8 leading-snug">{t('Choose an icon')}</DialogTitle>
                        </DialogHeader>
                        <div className="grid grid-cols-[repeat(auto-fill,minmax(5.5rem,1fr))] gap-1.5">
                            {Object.entries(typeIcons).map(([name, { icon: Choice, label }]) => (
                                <button
                                    key={name}
                                    type="button"
                                    aria-pressed={draft.icon === name}
                                    className="flex flex-col items-center gap-1.5 rounded-lg border border-transparent px-1 py-3 text-center text-xs outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 aria-pressed:border-primary aria-pressed:bg-muted aria-pressed:font-semibold"
                                    onClick={() => {
                                        change((old) => ({ ...old, icon: name }));
                                        setPicking(false);
                                    }}
                                >
                                    <Choice className="size-5.5" />
                                    <span>{t(label)}</span>
                                </button>
                            ))}
                        </div>
                    </DialogContent>
                </Dialog>
            )}
        </>
    );
}
