module Ui.Banner exposing (Kind(..), view)

{-| The banner: a loud, bordered notice block for page-level messages —
the danger zone, plan deprecation warnings, stale-snapshot notices.
Four near-identical copies across the dashboard collapse into this one
API.
-}

import Html exposing (Attribute, Html, button, div, p, text)
import Html.Attributes
import Html.Events


{-| The banner's tone. The default is neutral — a hairline frame with
no status to color it. `Success`, `Warning` and `Destructive` tint
it; `Destructive` is the danger zone.
-}
type Kind
    = Neutral
    | Success
    | Warning
    | Destructive


kindClass : Kind -> Maybe String
kindClass kind =
    case kind of
        Neutral ->
            Nothing

        Success ->
            Just "success"

        Warning ->
            Just "warning"

        Destructive ->
            Just "destructive"


{-| Render a banner. `action` rides under the copy (usually a danger
solid or primary button); `onDismiss` makes the banner dismissible
with a ghost button when present.
-}
view :
    { kind : Kind
    , title : String
    , body : String
    , action : Maybe { label : String, onClick : msg }
    , onDismiss : Maybe msg
    , attributes : List (Attribute msg)
    }
    -> Html msg
view config =
    let
        actionHtml =
            case config.action of
                Just action ->
                    [ button
                        [ Html.Attributes.type_ "button"
                        , Html.Events.onClick action.onClick
                        ]
                        [ text action.label ]
                    ]

                Nothing ->
                    []

        dismissHtml =
            case config.onDismiss of
                Just onDismiss ->
                    [ button
                        [ Html.Attributes.type_ "button"
                        , Html.Attributes.class "ghost"
                        , Html.Events.onClick onDismiss
                        ]
                        [ text "Dismiss" ]
                    ]

                Nothing ->
                    []
    in
    div
        [ Html.Attributes.classList
            (( "banner", True )
                :: (kindClass config.kind
                        |> Maybe.map (\cls -> [ ( cls, True ) ])
                        |> Maybe.withDefault []
                   )
            )
        ]
        ([ p [ Html.Attributes.class "title" ] [ text config.title ]
         , p [] [ text config.body ]
         ]
            ++ actionHtml
            ++ dismissHtml
        )
