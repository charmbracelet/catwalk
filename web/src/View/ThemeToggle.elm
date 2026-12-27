module View.ThemeToggle exposing (view)

{-| The theme button, ported from Gem's `Shell.themeToggle` button variant.

One control, three stacked glyphs, one per preference. The active glyph
fades and turns into place with CSS, keyed off `data-theme-state`.

-}

import Html exposing (Html)
import Html.Attributes as A
import Logic exposing (Theme(..))
import Svg
import Svg.Attributes as S
import Ui.Button


values : List Theme
values =
    [ Light, System, Dark ]


view : (Theme -> msg) -> Theme -> Html msg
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
        , icon = Just (Html.div [ A.class "theme-toggle-glyph" ] (List.map glyph values))
        , onClick = onTheme next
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


{-| Three draws: `sun`, `sun-moon` and `moon`. A slot carries the outline
for each preference it belongs to, so a glyph only draws the paths its
preference needs.
-}
glyph : Theme -> Html Never
glyph theme =
    Svg.svg
        [ S.viewBox "0 0 24 24"
        , S.class "theme-glyph"
        , A.attribute "data-glyph" (stateName theme)
        , A.attribute "aria-hidden" "true"
        , S.fill "none"
        , S.stroke "currentColor"
        , S.strokeWidth "2.25"
        , S.strokeLinecap "round"
        , S.strokeLinejoin "round"
        ]
        (glyphSlots
            |> List.filter (shows theme)
            |> List.map (glyphPath theme)
        )


shows : Theme -> GlyphSlot -> Bool
shows theme slot =
    List.member (stateName theme) slot.show


glyphPath : Theme -> GlyphSlot -> Html Never
glyphPath theme slot =
    Svg.path
        [ S.d (outline theme slot)
        , S.stroke "currentColor"
        , S.strokeWidth "2.25"
        , S.strokeLinecap "round"
        , S.strokeLinejoin "round"
        ]
        []


outline : Theme -> GlyphSlot -> String
outline theme slot =
    case theme of
        Light ->
            slot.light

        System ->
            slot.system

        Dark ->
            slot.dark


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
