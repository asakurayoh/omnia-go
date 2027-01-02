import type { ItemNameText } from '@/components/item-name';
import type { Field } from '@/components/type-editor/draft';

/** A type, as the pages of its items have it: `ShownType` of `handlers/collectiontypes`. */
export interface ShownType {
    id: number;
    name: string;
    plural: string;
    icon: string;
    definition: { image_label: string; fields: Field[] };
}

/** An item in a list: `ListedItem` of `handlers/collectiontypes`. */
export interface ListedItem extends ItemNameText {
    id: number;
    /** An address, or empty. */
    thumbnail: string;
}
