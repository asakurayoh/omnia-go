/** A part of the name of an item: `NamePiece` of `models/item_name.go`. */
export interface NamePiece {
    text: string;
    muted: boolean;
}

export interface ItemNameText {
    title: NamePiece[];
    subtitle: NamePiece[];
}

/** The title without its appearance: `ItemName.String` of `models/item_name.go`. */
export const plainTitle = (name: ItemNameText) =>
    name.title
        .map((piece) => piece.text)
        .join('')
        .trim();

/** A zone of a name, whose muted pieces are paler. */
export function NamePieces({ pieces }: { pieces: NamePiece[] }) {
    // Each piece brings the spaces and the punctuation that separate it from the one before.
    return pieces.map((piece, index) =>
        piece.muted ? (
            <span key={index} className="font-normal text-muted-foreground">
                {piece.text}
            </span>
        ) : (
            piece.text
        ),
    );
}

/** The title of an item, and its subtitle when it has one. A `group` around it underlines the title on hover. */
export function ItemName({ name }: { name: ItemNameText }) {
    return (
        <div className="flex min-w-0 flex-col gap-0.5 wrap-anywhere">
            <span className="font-medium group-hover:underline">
                <NamePieces pieces={name.title} />
            </span>
            {name.subtitle.length > 0 && (
                <span className="text-sm text-muted-foreground">
                    <NamePieces pieces={name.subtitle} />
                </span>
            )}
        </div>
    );
}
