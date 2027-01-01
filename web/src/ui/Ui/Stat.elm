module Ui.Stat exposing (view)

{-| The big-number readout: a figure with a caption riding it, used for
counts ("6 members"), amounts ("$42.00"), and plan prices.
-}

import Html exposing (Attribute, Html, div, span, text)
import Html.Attributes


{-| Render a stat: `value` is the large figure, `caption` the small
label beside or under it.
-}
view :
    { value : String
    , caption : Maybe String
    , attributes : List (Attribute msg)
    }
    -> Html msg
view config =
    div ([ Html.Attributes.class "count" ] ++ config.attributes)
        [ span [ Html.Attributes.class "figure" ] [ text config.value ]
        , case config.caption of
            Just caption ->
                span [ Html.Attributes.class "muted" ] [ text caption ]

            Nothing ->
                Html.text ""
        ]
