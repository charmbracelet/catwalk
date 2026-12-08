module View.ThemeToggle exposing (view)

{-| The theme button, ported from Gem's `Shell.themeToggle` button variant.

One control, one set of strokes: the same nine paths carry every
preference, so a change morphs each path from its current outline into
the next instead of hiding one glyph and drawing another. The morph
itself is `web/src/theme-toggle.ts`, driven by `data-theme-state`.

-}

import Html exposing (Html)
import Html.Attributes as A
import Logic exposing (Theme(..))
import Svg
import Svg.Attributes as S
import Ui.Button
import Ui.Tabs


values : List Theme
values =
    [ Light, System, Dark ]


view : (Ui.Tabs.Msg Theme -> msg) -> Theme -> Html msg
view onTheme theme =
    let
        nextIndex =
            modBy (List.length values) (themeIndexIn theme values + 1)

        next =
            values
                |> List.drop nextIndex
                |> List.head
                |> Maybe.withDefault Dark

        state =
            stateName theme
    in
    Ui.Button.view
        { label = ""
        , variant = Ui.Button.Ghost
        , size = Ui.Button.Xs
        , wide = False
        , disabled = False
        , busy = Nothing
        , icon = Just (Html.div [ A.class "theme-toggle-glyph" ] [ glyph state ])
        , onClick = onTheme (Ui.Tabs.Select nextIndex next)
        , attributes =
            [ A.class "theme-toggle"
            , A.attribute "data-theme-state" state
            , A.attribute "aria-label" ("Theme: " ++ state)
            , A.title ("Switch to " ++ stateName next)
            ]
        }


stateName : Theme -> String
stateName theme =
    case theme of
        Light ->
            "light"

        System ->
            "system"

        Dark ->
            "dark"


themeIndexIn : Theme -> List Theme -> Int
themeIndexIn theme themes =
    themes
        |> List.indexedMap Tuple.pair
        |> List.filter (\( _, value ) -> value == theme)
        |> List.head
        |> Maybe.map Tuple.first
        |> Maybe.withDefault 0


{-| Three draws on one set of paths: `sun`, `sun-moon` and `moon`. A path
carries the outline for each preference it belongs to and the preferences
it belongs to (`show`), so a change morphs what stays and draws out or in
what does not.
-}
glyph : String -> Html Never
glyph state =
    Svg.svg
        [ S.viewBox "0 0 24 24"
        , S.class "theme-glyph"
        , S.fill "none"
        , S.stroke "currentColor"
        , S.strokeWidth "2.25"
        , S.strokeLinecap "round"
        , S.strokeLinejoin "round"
        ]
        (List.map (glyphPath state) glyphSlots)


glyphPath : String -> GlyphSlot -> Html Never
glyphPath state slot =
    Svg.path
        [ S.d
            (case state of
                "light" ->
                    slot.light

                "dark" ->
                    slot.dark

                _ ->
                    slot.system
            )
        , S.stroke "currentColor"
        , S.strokeWidth "2.25"
        , S.strokeLinecap "round"
        , S.strokeLinejoin "round"
        , A.attribute "data-light" slot.light
        , A.attribute "data-system" slot.system
        , A.attribute "data-dark" slot.dark
        , A.attribute "data-show" (String.join " " slot.show)
        ]
        []


type alias GlyphSlot =
    { show : List String
    , light : String
    , system : String
    , dark : String
    }


{-| The body and the eight spokes of the sun. The sun-moon keeps the body
and the three spokes nearest its own rays; everything else draws out.
-}
glyphSlots : List GlyphSlot
glyphSlots =
    let
        body light system dark =
            { show = [ "light", "system", "dark" ]
            , light = light
            , system = system
            , dark = dark
            }

        spoke light system show =
            { show = show, light = light, system = system, dark = light }
    in
    [ body
        "M12 8a4 4 0 1 1 0 8 4 4 0 1 1 0-8Z"
        "M14.837 16.385a6 6 0 1 1-7.223-7.222c.624-.147.97.66.715 1.248a4 4 0 0 0 5.26 5.259c.589-.255 1.396.09 1.248.715"
        "M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401"
    , spoke "M12 2v2" "M12 2v2" [ "light", "system" ]
    , spoke "M20 12h2" "M20 12h2" [ "light", "system" ]
    , spoke "m19.07 4.93-1.41 1.41" "m19 5-1.256 1.256" [ "light", "system" ]
    , spoke "M12 20v2" "M12 20v2" [ "light" ]
    , spoke "m4.93 4.93 1.41 1.41" "m4.93 4.93 1.41 1.41" [ "light" ]
    , spoke "m17.66 17.66 1.41 1.41" "m17.66 17.66 1.41 1.41" [ "light" ]
    , spoke "M2 12h2" "M2 12h2" [ "light" ]
    , spoke "m6.34 17.66-1.41 1.41" "m6.34 17.66-1.41 1.41" [ "light" ]
    ]
