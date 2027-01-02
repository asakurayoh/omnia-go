import { router } from '@inertiajs/react';
import { type KeyboardEvent, type RefObject, useRef, useState } from 'react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { SubmitButton } from '@/components/submit-button';
import { CollectionsStep } from '@/components/type-editor/collections-step';
import { DefinitionStep } from '@/components/type-editor/definition-step';
import {
    type Draft,
    draftOf,
    type ListedCollection,
    type ListedType,
    newDraft,
    type Problem,
    problemOf,
    requestOf,
    stepOfError,
} from '@/components/type-editor/draft';
import { FieldsStep } from '@/components/type-editor/fields-step';
import { HeaderStep } from '@/components/type-editor/header-step';
import { PageStep } from '@/components/type-editor/page-step';
import { Button } from '@/components/ui/button';
import { DialogClose, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { UnsavedDialog, useUnsavedChanges } from '@/components/unsaved-dialog';
import { type Text, translateMessage, useLanguage, useTranslate } from '@/lib/translate';
import { toast } from '@/lib/toast';
import { cn } from '@/lib/utils';

const steps: { title: Text; text: Text }[] = [
    {
        title: 'Definition',
        text: 'Name what you want to catalogue and choose the icon that will stand for it in the menu.',
    },
    { title: 'Fields', text: 'Fields are the details to note about each item. Drag them to change their order.' },
    {
        title: 'Header',
        text: 'The header names the item on its page and in lists. Add fields to each zone, then drag them to move them.',
    },
    { title: 'Page', text: 'Add fields to each zone of the page, then drag them to move them.' },
    { title: 'Collections', text: 'The collections where you will be able to add this type of item.' },
];

interface EditorProps {
    /** The address of the list of types. */
    address: string;
    /** The type to edit. Without it, the editor creates one. */
    type?: ListedType;
    types: ListedType[];
    collections: ListedCollection[];
    /** The step that it opens on, from 0. */
    initialStep: number;
}

interface Props extends EditorProps {
    open: boolean;
    onOpenChange: (open: boolean) => void;
}

/** Creates a type of item in five steps, or edits one in five tabs. */
export function TypeEditorDialog({ open, onOpenChange, ...props }: Props) {
    const name = useRef<HTMLInputElement>(null);

    return (
        <UnsavedDialog open={open} onOpenChange={onOpenChange}>
            <DialogContent
                initialFocus={props.type ? undefined : name}
                className="flex h-[calc(100dvh-2rem)] max-h-[52rem] flex-col gap-0 overflow-hidden p-0 wrap-anywhere sm:max-w-[calc(100%-2rem)] md:max-w-[52rem] max-md:h-dvh max-md:max-h-none max-md:max-w-full max-md:rounded-none"
            >
                {/* The dialog unmounts it when it closes, which forgets what was typed. */}
                <TypeEditor {...props} nameField={name} onSaved={() => onOpenChange(false)} />
            </DialogContent>
        </UnsavedDialog>
    );
}

function TypeEditor({
    address,
    type,
    types,
    collections,
    initialStep,
    nameField,
    onSaved,
}: EditorProps & { nameField: RefObject<HTMLInputElement | null>; onSaved: () => void }) {
    const t = useTranslate();
    const language = useLanguage();
    const [initial] = useState<Draft>(() =>
        type
            ? // Opened on its collections, it is there to choose one.
              draftOf(type, collections, initialStep === steps.length - 1, t('My collection'))
            : newDraft({ title: t('Title'), image: t('Image'), collection: t('My collection') }, collections),
    );
    const [draft, setDraft] = useState(initial);
    const [step, setStep] = useState(initialStep);
    const [error, setError] = useState<string>();
    const [processing, setProcessing] = useState(false);
    // What saving would cost the items, as the server says it, and whether the page asks about it.
    const [effects, setEffects] = useState('');
    const [asking, setAsking] = useState(false);
    const body = useRef<HTMLDivElement>(null);
    const creating = type === undefined;
    useUnsavedChanges(JSON.stringify(draft) !== JSON.stringify(initial));

    function change(next: (draft: Draft) => Draft) {
        setDraft(next);
        setError(undefined);
    }

    function goTo(next: number) {
        setStep(next);
        setError(undefined);
        body.current?.scrollTo({ top: 0 });
    }

    const check = (of: number) =>
        problemOf(
            draft,
            of,
            types.filter((other) => other.id !== type?.id).map((other) => other.name),
            collections.length > 0,
        );

    function refuse(at: number, message: string) {
        goTo(at);
        setError(message);
    }

    const say = ({ text, values }: Problem) => t(text, values);

    function next() {
        const problem = check(step);
        if (problem) {
            setError(say(problem));
        } else {
            goTo(step + 1);
        }
    }

    /** `confirmed` is what the person accepted to lose: the server asks again if it changed since. */
    function save(confirmed = '') {
        for (let of = 0; of < steps.length; of++) {
            const problem = check(of);
            if (problem) {
                refuse(of, say(problem));

                return;
            }
        }

        const data = requestOf(draft, collections);
        const name = data.name.trim();
        router.visit(type ? `${address}/${type.id}` : address, {
            method: type ? 'put' : 'post',
            data: { ...data, confirmed_effects: confirmed },
            preserveScroll: true,
            // A refusal keeps the editor open, with what was typed.
            preserveState: true,
            onStart: () => setProcessing(true),
            onFinish: () => setProcessing(false),
            onSuccess: () => {
                onSaved();
                toast.success(savedMessage(name, data));
            },
            onError: (errors) => {
                setAsking(errors.effects !== undefined);
                if (errors.effects) {
                    setEffects(errors.effects);

                    return;
                }
                const first = Object.entries(errors).sort(([a], [b]) => stepOfError(a) - stepOfError(b))[0];
                if (first) {
                    refuse(stepOfError(first[0]), translateMessage(language, first[1]));
                }
            },
        });
    }

    function savedMessage(name: string, data: ReturnType<typeof requestOf>) {
        if (!creating) {
            return t('The type “:name” was saved.', { name });
        }
        const chosen = data.create_collection
            ? [data.collection_name.trim()]
            : collections.filter(({ id }) => data.collections.includes(id)).map((collection) => collection.name);

        return chosen.length
            ? t('“:name” is in :collections.', {
                  name: data.plural.trim(),
                  collections: chosen.map((collection) => t('“:name”', { name: collection })).join(', '),
              })
            : t('The type “:name” was created.', { name });
    }

    function advanceOnEnter(event: KeyboardEvent) {
        if (event.key === 'Enter' && !event.nativeEvent.isComposing) {
            event.preventDefault();
            if (creating) {
                next();
            }
        }
    }

    const last = step === steps.length - 1;

    return (
        <Tabs value={step} onValueChange={(value) => goTo(value as number)} className="min-h-0 flex-1 gap-0">
            <DialogHeader className="border-b p-4 pb-2">
                <DialogTitle className="pr-8 leading-snug">
                    {type ? t('Edit: :name', { name: type.name }) : t('New item type')}
                </DialogTitle>
                {creating ? (
                    <ol className="flex flex-wrap items-center gap-x-4 gap-y-1 py-1 max-md:gap-x-2.5">
                        {steps.map(({ title }, index) => (
                            <StepMarker
                                key={title}
                                number={index + 1}
                                title={t(title)}
                                current={index === step}
                                onClick={index < step ? () => goTo(index) : undefined}
                            />
                        ))}
                    </ol>
                ) : (
                    <div className="overflow-x-auto pb-1.5">
                        <TabsList variant="line" className="max-sm:gap-0">
                            {steps.map(({ title }, index) => (
                                <TabsTrigger key={title} value={index} className="px-2 max-sm:px-1">
                                    {t(title)}
                                </TabsTrigger>
                            ))}
                        </TabsList>
                    </div>
                )}
            </DialogHeader>
            <div ref={body} className="min-h-0 flex-1 overflow-y-auto p-4">
                {/* The key gives each step its own panel, and its own state. */}
                <StepPanel key={step} tab={!creating} value={step}>
                    <p className="text-muted-foreground">{t(steps[step].text)}</p>
                    {step === 0 && (
                        <DefinitionStep draft={draft} change={change} nameField={nameField} onEnter={advanceOnEnter} />
                    )}
                    {step === 1 && <FieldsStep draft={draft} change={change} />}
                    {step === 2 && <HeaderStep draft={draft} change={change} />}
                    {step === 3 && <PageStep draft={draft} change={change} />}
                    {step === 4 && (
                        <CollectionsStep
                            draft={draft}
                            change={change}
                            collections={collections}
                            itemCounts={type?.itemCounts}
                        />
                    )}
                </StepPanel>
            </div>
            <div className="flex flex-wrap items-center justify-end gap-2 border-t bg-muted/50 p-4">
                <p role="alert" className="min-w-0 flex-1 basis-48 text-destructive empty:basis-0">
                    {error}
                </p>
                {creating && step > 0 ? (
                    <Button variant="outline" onClick={() => goTo(step - 1)}>
                        {t('Back')}
                    </Button>
                ) : (
                    <DialogClose render={<Button variant="outline" />}>{t('Cancel')}</DialogClose>
                )}
                {creating && !last ? (
                    // Its own key: the click must not reach the button that takes its place.
                    <Button key="next" onClick={next}>
                        {t('Continue')}
                    </Button>
                ) : (
                    <SubmitButton key="save" type="button" processing={processing} onClick={() => save()}>
                        {t(creating ? 'Create the type' : 'Save')}
                    </SubmitButton>
                )}
            </div>
            <ConfirmDialog
                open={asking}
                onOpenChange={setAsking}
                title={t('Before you save')}
                description={effects}
                confirm={t('Save anyway')}
                processing={processing}
                onConfirm={() => save(effects)}
            />
        </Tabs>
    );
}

/** The content of a step, which is the panel of a tab when editing. */
function StepPanel({ tab, value, children }: { tab: boolean; value: number; children: React.ReactNode }) {
    const className = 'flex flex-col gap-4';

    return tab ? (
        <TabsContent value={value} className={className}>
            {children}
        </TabsContent>
    ) : (
        <div className={className}>{children}</div>
    );
}

/** A step of the creation, which is a button once completed. Small screens only name the current one. */
function StepMarker({
    number,
    title,
    current,
    onClick,
}: {
    number: number;
    title: string;
    current: boolean;
    onClick?: () => void;
}) {
    const content = (
        <>
            <span
                className={cn(
                    'flex size-6 items-center justify-center rounded-full border text-xs',
                    (current || onClick) && 'border-primary bg-primary text-primary-foreground',
                )}
            >
                {number}
            </span>
            <span className={current ? 'font-semibold' : 'max-md:sr-only'}>{title}</span>
        </>
    );
    const row = 'flex items-center gap-1.5';

    return (
        <li aria-current={current ? 'step' : undefined} className={current ? undefined : 'text-muted-foreground'}>
            {onClick ? (
                <button
                    type="button"
                    onClick={onClick}
                    className={cn(
                        row,
                        'rounded-full outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50',
                    )}
                >
                    {content}
                </button>
            ) : (
                <span className={row}>{content}</span>
            )}
        </li>
    );
}
