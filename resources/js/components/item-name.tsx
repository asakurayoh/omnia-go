/** A part of the name of an item: `NamePiece` of `models/item_name.go`. */
export interface NamePiece {
    text: string;
    muted: boolean;
}

export interface ItemNameText {
    title: NamePiece[];
    subtitle: NamePiece[];
}

function Pieces({ pieces }: { pieces: NamePiece[] }) {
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

/** The title of an item, and its subtitle when it has one. */
export function ItemName({ name }: { name: ItemNameText }) {
    return (
        <div className="flex min-w-0 flex-col gap-0.5 wrap-anywhere">
            <span className="font-medium">
                <Pieces pieces={name.title} />
            </span>
            {name.subtitle.length > 0 && (
                <span className="text-sm text-muted-foreground">
                    <Pieces pieces={name.subtitle} />
                </span>
            )}
        </div>
    );
}
