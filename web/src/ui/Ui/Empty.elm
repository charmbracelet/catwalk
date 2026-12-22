module Ui.Empty exposing (card, text)

{-| Empty and placeholder states. The plain `text` variant covers
loading, failed, disabled, and no-match messages (the same `p.empty`
every page leans on); the `card` variant is the call-to-action shown
when a list has nothing yet.
-}

import Html exposing (Html, button, div, h3, p, text)
import Html.Attributes
import Html.Events


{-| A plain quiet line: "Loading…", "No matching results."
-}
text : String -> Html msg
text message =
    p [ Html.Attributes.class "empty" ] [ Html.text message ]


{-| The empty-list CTA: heading, one line of guidance, and a primary
button to start.
-}
card :
    { title : String
    , body : String
    , ctaLabel : String
    , onCta : msg
    }
    -> Html msg
card config =
    div [ Html.Attributes.class "empty-card" ]
        [ h3 [] [ text config.title ]
        , p [] [ text config.body ]
        , button
            [ Html.Attributes.class "primary"
            , Html.Attributes.type_ "button"
            , Html.Events.onClick config.onCta
            ]
            [ text config.ctaLabel ]
        ]
