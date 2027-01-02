// What the editor of a type changes, and the pure functions that change it.
import { inOrder } from '@/lib/in-order';
import { suggestedPlural } from '@/lib/plural';
import type { ItemCounts } from '@/lib/item-counts';
import type { Language, Text } from '@/lib/translate';

export type FieldKind = 'text' | 'long_text' | 'number' | 'boolean';

export const fieldKinds: { value: FieldKind; label: Text }[] = [
    { value: 'text', label: 'Text' },
    { value: 'long_text', label: 'Long text' },
    { value: 'number', label: 'Number' },
    { value: 'boolean', label: 'Yes or no' },
];

export const maxFields = 100;
export const maxHeadings = 20;
export const maxAffix = 50;

export interface Field {
    id: string;
    name: string;
    kind: FieldKind;
    required: boolean;
}

export interface HeadingField {
    field_id: string;
    before: string;
    after: string;
    muted: boolean;
}

export interface PageField {
    field_id: string;
    show_label: boolean;
}

export type HeadingZones = { title: HeadingField[]; subtitle: HeadingField[] };

export type PageAreas = { wide: PageField[]; narrow: PageField[]; full: PageField[] };

interface SavedHeading extends HeadingZones {
    needs: string[];
}

export interface Heading extends SavedHeading {
    /** Identifies the model in the page only. */
    key: string;
    /** A model just added, whose first title field becomes its condition. */
    fresh?: boolean;
}

export interface ListedType {
    id: number;
    name: string;
    plural: string;
    icon: string;
    definition: { image_label: string; fields: Field[]; headings: SavedHeading[]; page: PageAreas };
    collectionIds: number[];
    /** How many items of the type each collection has, by its ID. Those without any are left out. */
    itemCounts: ItemCounts;
}

export interface ListedCollection {
    id: number;
    name: string;
}

export interface Draft {
    name: string;
    plural: string;
    icon: string;
    imageLabel: string;
    fields: Field[];
    headings: Heading[];
    page: PageAreas;
    collections: number[];
    createCollection: boolean;
    collectionName: string;
}

/** An ID that no other field has. `crypto.randomUUID` only exists on secure pages. */
export function randomId(): string {
    return Array.from(crypto.getRandomValues(new Uint8Array(12)), (byte) => byte.toString(16).padStart(2, '0')).join(
        '',
    );
}

export const headingField = (fieldId: string): HeadingField => ({
    field_id: fieldId,
    before: '',
    after: '',
    muted: false,
});

export const pageField = (fieldId: string): PageField => ({ field_id: fieldId, show_label: true });

interface NewTexts {
    title: string;
    image: string;
    collection: string;
}

/** The draft of a new type, which starts with a title. */
export function newDraft(texts: NewTexts, collections: ListedCollection[]): Draft {
    const title: Field = { id: randomId(), name: texts.title, kind: 'text', required: true };

    return {
        name: '',
        plural: '',
        icon: 'shapes',
        imageLabel: texts.image,
        fields: [title],
        headings: [{ key: randomId(), title: [headingField(title.id)], subtitle: [], needs: [] }],
        page: { wide: [], narrow: [], full: [] },
        collections: collections.length === 1 ? [collections[0].id] : [],
        createCollection: true,
        collectionName: texts.collection,
    };
}

/** The draft of a type being edited. `createCollection` is for a space without a collection. */
export function draftOf(
    type: ListedType,
    collections: ListedCollection[],
    createCollection: boolean,
    collectionName: string,
): Draft {
    const { definition } = type;

    return {
        name: type.name,
        plural: type.plural,
        icon: type.icon,
        imageLabel: definition.image_label,
        fields: definition.fields,
        headings: definition.headings.map((heading) => ({ ...heading, key: randomId() })),
        page: definition.page,
        collections: inOrder(collections, type.collectionIds),
        createCollection,
        collectionName,
    };
}

/** Renames the type. The plural follows until someone changes it. */
export function rename(draft: Draft, name: string, language: Language): Draft {
    const follows = draft.plural === suggestedPlural(draft.name, language);

    return { ...draft, name, plural: follows ? suggestedPlural(name, language) : draft.plural };
}

/** Adds the field, when its ID is empty, or replaces it. */
export function saveField(draft: Draft, field: Field): Draft {
    const saved = { ...field, required: field.kind !== 'boolean' && field.required };

    return {
        ...draft,
        fields: field.id
            ? draft.fields.map((other) => (other.id === field.id ? saved : other))
            : [...draft.fields, { ...saved, id: randomId() }],
    };
}

/** Deletes the field, from the headings and the page too. */
export function deleteField(draft: Draft, id: string): Draft {
    const without = <Entry extends { field_id: string }>(entries: Entry[]) =>
        entries.filter((entry) => entry.field_id !== id);

    return {
        ...draft,
        fields: draft.fields.filter((field) => field.id !== id),
        headings: draft.headings.map((heading) => ({
            ...heading,
            title: without(heading.title),
            subtitle: without(heading.subtitle),
            needs: heading.needs.filter((need) => need !== id),
        })),
        page: { wide: without(draft.page.wide), narrow: without(draft.page.narrow), full: without(draft.page.full) },
    };
}

export const fieldName = (fields: Field[], id: string) => fields.find((field) => field.id === id)?.name ?? '';

/** Puts the entry in the place of the one of the same field. */
export const replaceEntry = <Entry extends { field_id: string }>(entries: Entry[], saved: Entry) =>
    entries.map((entry) => (entry.field_id === saved.field_id ? saved : entry));

const hasNoCondition = (heading: Heading) => heading.needs.length === 0;

/**
 * Whether the model suits every item: it has no condition, and a required field keeps its title from being empty. An
 * item skips a model whose title would be: see `HeadingFor` in `models/item_name.go`.
 */
export const alwaysSuits = (heading: Heading, fields: Field[]) =>
    hasNoCondition(heading) &&
    heading.title.some((entry) => fields.some((field) => field.id === entry.field_id && field.required));

/** Adds a model before the one without a condition, which could keep it from being used. */
export function addHeading(draft: Draft): Draft {
    const always = draft.headings.findIndex(hasNoCondition);
    const added: Heading = { key: randomId(), title: [], subtitle: [], needs: [], fresh: true };

    return { ...draft, headings: draft.headings.toSpliced(always < 0 ? draft.headings.length : always, 0, added) };
}

function changeHeading(draft: Draft, key: string, change: (heading: Heading) => Heading): Draft {
    return { ...draft, headings: draft.headings.map((heading) => (heading.key === key ? change(heading) : heading)) };
}

/** Changes the fields of the zones of a model, and its condition with them. */
export function setZones(draft: Draft, key: string, { title, subtitle }: HeadingZones): Draft {
    return changeHeading(draft, key, (heading) => {
        const shown = [...title, ...subtitle].map((entry) => entry.field_id);
        const needs = heading.needs.filter((need) => shown.includes(need));
        const first = heading.fresh && heading.title.length === 0 && draft.headings.length > 1 && needs.length === 0;

        return {
            ...heading,
            title,
            subtitle,
            needs: first && title.length === 1 ? [title[0].field_id] : needs,
            fresh: heading.fresh && title.length === 0,
        };
    });
}

export function setNeed(draft: Draft, key: string, fieldId: string, needed: boolean): Draft {
    return changeHeading(draft, key, (heading) => ({
        ...heading,
        fresh: false,
        needs: needed ? [...heading.needs, fieldId] : heading.needs.filter((need) => need !== fieldId),
    }));
}

/** What the server receives. It refuses collections that the space doesn't have, so only the others are sent. */
export function requestOf(draft: Draft, collections: ListedCollection[]) {
    return {
        name: draft.name,
        plural: draft.plural,
        icon: draft.icon,
        definition: {
            image_label: draft.imageLabel,
            fields: draft.fields.map((field) => ({ ...field })),
            headings: draft.headings.map(({ title, subtitle, needs }) => ({
                title: title.map((entry) => ({ ...entry })),
                subtitle: subtitle.map((entry) => ({ ...entry })),
                needs,
            })),
            page: {
                wide: draft.page.wide.map((entry) => ({ ...entry })),
                narrow: draft.page.narrow.map((entry) => ({ ...entry })),
                full: draft.page.full.map((entry) => ({ ...entry })),
            },
        },
        collections: draft.collections.filter((id) => collections.some((collection) => collection.id === id)),
        create_collection: collections.length === 0 && draft.createCollection,
        collection_name: draft.collectionName,
    };
}

export interface Problem {
    text: Text;
    values?: Record<string, number>;
}

/** The first thing to fix on a step, before going further. */
export function problemOf(
    draft: Draft,
    step: number,
    otherNames: string[],
    hasCollections: boolean,
): Problem | undefined {
    switch (step) {
        case 0: {
            const name = draft.name.trim().toLocaleLowerCase();
            if (!name) {
                return { text: 'Give the type a name.' };
            }
            if (!draft.plural.trim()) {
                return { text: 'Enter a plural.' };
            }

            return otherNames.some((other) => other.toLocaleLowerCase() === name)
                ? { text: 'This type already exists.' }
                : undefined;
        }
        case 1:
            return draft.fields.length ? undefined : { text: 'Add at least one field.' };
        case 2: {
            const empty = draft.headings.findIndex((heading) => heading.title.length === 0);

            return empty < 0
                ? undefined
                : { text: 'Put at least one field in the title zone of model :number.', values: { number: empty + 1 } };
        }
        case 4:
            return !hasCollections && draft.createCollection && !draft.collectionName.trim()
                ? { text: 'Give the collection a name.' }
                : undefined;
        default:
            return undefined;
    }
}

/** The step where the server's error on this input belongs. */
export function stepOfError(key: string): number {
    if (key.startsWith('definition.headings')) {
        return 2;
    }
    if (key.startsWith('definition.page')) {
        return 3;
    }
    if (key.startsWith('definition.')) {
        return 1;
    }

    return ['collections', 'collection_name'].includes(key) ? 4 : 0;
}
