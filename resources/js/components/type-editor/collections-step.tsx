import { CheckList } from '@/components/check-list';
import type { Draft, ListedCollection } from '@/components/type-editor/draft';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { type ItemCounts, useLockedByItems } from '@/lib/item-counts';
import { useTranslate } from '@/lib/translate';

interface Props {
    draft: Draft;
    change: (change: (draft: Draft) => Draft) => void;
    collections: ListedCollection[];
    /** How many items of the type each collection has. */
    itemCounts?: ItemCounts;
}

export function CollectionsStep({ draft, change, collections, itemCounts }: Props) {
    const t = useTranslate();
    const locked = useLockedByItems(itemCounts);

    return (
        <>
            {collections.length > 0 ? (
                <CheckList
                    items={collections}
                    checked={draft.collections}
                    locked={locked}
                    onChange={(ids) => change((old) => ({ ...old, collections: ids }))}
                >
                    {(collection) => <span className="min-w-0 leading-normal wrap-anywhere">{collection.name}</span>}
                </CheckList>
            ) : (
                <>
                    <Label>
                        <Switch
                            checked={draft.createCollection}
                            onCheckedChange={(createCollection) => change((old) => ({ ...old, createCollection }))}
                        />
                        {t('Create my first collection')}
                    </Label>
                    {draft.createCollection && (
                        <div className="flex flex-col gap-2">
                            <Label htmlFor="type-collection">{t('Collection name')}</Label>
                            <Input
                                id="type-collection"
                                autoComplete="off"
                                maxLength={255}
                                value={draft.collectionName}
                                onChange={(event) => change((old) => ({ ...old, collectionName: event.target.value }))}
                            />
                        </div>
                    )}
                </>
            )}
            <p className="text-muted-foreground">
                {t(
                    "Optional. Without a collection, the type doesn't appear in the menu, but it stays in “Item types”.",
                )}
            </p>
        </>
    );
}
