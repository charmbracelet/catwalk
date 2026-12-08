module Ui.SearchBox exposing (Size(..), view)

{-| A search input with a clear button that appears while there is text
to clear. Shared by the API-keys and models toolbars in the reference
app.
-}

import Html exposing (Attribute, Html, button, div, input)
import Html.Attributes exposing (attribute, type_, value)
import Html.Events
import Ui.Icon


{-| The control height. `Regular` matches toolbar controls; `Compact`
is the dense height used next to compact buttons and dropdowns.
-}
type Size
    = Regular
    | Compact


{-| Render a search box. The clear button fades in while there is text
and fades out again when the box empties; it stays mounted so the
fade-out can play and is inert while hidden. Clicking it sends
`onClear`; the caller is responsible for emptying the query (and, if
it likes, refocusing the input).
-}
view :
    { id : String
    , value : String
    , placeholder : String
    , onInput : String -> msg
    , onClear : msg
    , size : Size
    , attributes : List (Attribute msg)
    }
    -> Html msg
view config =
    let
        hasText =
            not (String.isEmpty config.value)

        compactClass =
            case config.size of
                Regular ->
                    []

                Compact ->
                    [ ( "compact", True ) ]
    in
    div
        ([ Html.Attributes.classList (( "search-box", True ) :: compactClass) ]
            ++ config.attributes
        )
        [ input
            [ type_ "search"
            , Html.Attributes.class "search"
            , Html.Attributes.id config.id
            , Html.Attributes.placeholder config.placeholder
            , value config.value
            , Html.Events.onInput config.onInput
            ]
            []
        , button
            [ Html.Attributes.classList [ ( "clear", True ), ( "visible", hasText ) ]
            , type_ "button"
            , Html.Events.onClick config.onClear
            , attribute "aria-label" "Clear search"
            , attribute "tabindex"
                (if hasText then
                    "0"

                 else
                    "-1"
                )
            ]
            [ Ui.Icon.view Ui.Icon.Clear ]
        ]
