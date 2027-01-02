# Translate Omnia

How to add a text or a language to the application. To learn which language a page is in, see
[How languages work](languages.md).

## Add a text

1. Write it in English in the code:

    | Where | How |
    | --- | --- |
    | A React component | `const t = useTranslate();`, then `t('Welcome back, :name!', { name })`, from `@/lib/translate` |
    | A sentence that holds an element | `<Translated text="Type :name to confirm" values={{ name: <CopyName name={shortName} /> }} />` |
    | Go: a title, `web.Invalid`, a refusal of a rate limit | `lang.Get(r, "Settings")` |
    | Go: `.Message(...)`, `field.Fail` and the names of fields | The text alone: the framework translates it |
    | A mail view | `{{__ "Open your space"}}` |
    | The subject of an email | `lang.Get(ctx, "Your space is ready")`, in `Build` |

2. Add it to `lang/fr.json`, with its translation.

`types:check` refuses a React text that `lang/fr.json` doesn't have. Nothing checks the texts of Go: a missing one is
shown in English.

Never join translated fragments: the order of words differs between languages. Use `:name` placeholders, which a test
requires to be the same in the translation as in the English text.

To announce the result of a request on the next page, see [Show a notification](ui-components.md#show-a-notification).

## Write French

Texts are in Québec French and address the reader with « vous ». Use *courriel*, the apostrophe `’`, the quotation marks
`« »` with no-break spaces, a no-break space before a colon, and no space before `;`, `!` and `?`. Put nothing between the
thousands of a number: *1200 éléments*. Don't let a sentence contract an article with a placeholder: write *l’espace
« :name »* rather than *de :name*.

## Update the texts of the framework

After you upgrade Laravel for Go:

1. Add its new texts to the file, with an empty translation:

    ```sh
    ddev laravel lang:publish fr
    ```

2. Translate them. A test fails until you do.

## Add a language

1. Add it to `models/language.go`, with its place in `Languages`, the order of the choices.
2. Add `lang/<code>.json`, and translate every entry of `fr.json` in it. `ddev laravel lang:publish <code>` starts it
   with the texts of the framework.
3. In `resources/js/lib/translate.ts`, add it to `Language` and `languages`, and make `translate` and `translateMessage`
   read its file.
4. In `resources/js/lib/plural.ts`, add its plural rule to `suggestedPlural`, which uses the English one for every language
   but French.
5. Make `TestEveryTextIsTranslated`, in `tests/feature/languages_test.go`, check its file too.
