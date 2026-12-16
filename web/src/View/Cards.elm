module View.Cards exposing (view)

import Array exposing (Array)
import Data.Catalog exposing (Entry)
import Data.Model as Model
import Data.Provider as Provider
import Format
import Html exposing (Html, article, code, div, img, p, span, text)
import Html.Attributes as Attr exposing (attribute, class)
import Html.Keyed
import Html.Lazy
import Logic
import Ui.CopyButton
import View.Capabilities as Capabilities


view :
    (Ui.CopyButton.Msg -> msg)
    -> Maybe String
    -> Logic.Slice
    -> Array Entry
    -> Html msg
view onCopy copiedId slice entries =
    let
        shown =
            Logic.sliceEntries slice entries
    in
    div [ class "catalog-virtual" ]
        [ spacer slice.top
        , Html.Keyed.node "div"
            [ class "catalog-grid" ]
            (List.map
                (\entry ->
                    ( entry.key
                    , Html.Lazy.lazy3 cardView
                        onCopy
                        (copiedId == Just entry.model.id)
                        entry
                    )
                )
                shown
            )
        , spacer slice.bottom
        ]


spacer : Float -> Html msg
spacer height =
    div
        [ class "catalog-spacer"
        , attribute "aria-hidden" "true"
        , Attr.style "height" (String.fromFloat (max 0 height) ++ "px")
        ]
        []


cardView : (Ui.CopyButton.Msg -> msg) -> Bool -> Entry -> Html msg
cardView onCopy isCopied entry =
    let
        model =
            entry.model

        copyModel =
            if isCopied then
                { copied = Just model.id }

            else
                { copied = Nothing }
    in
    article [ class "model-card" ]
        [ div [ class "model-head" ]
            [ providerMark entry.providerId
            , div [ class "model-body" ]
                [ p [ class "model-name" ] [ text model.name ]
                , p [ class "model-provider" ] [ text entry.providerName ]
                ]
            ]
        , div [ class "id-row" ]
            [ code [] [ text model.id ]
            , div [ class "model-copy" ]
                [ Html.map onCopy
                    (Ui.CopyButton.view
                        { text = model.id
                        , label = "Copy model id"
                        , attributes = []
                        }
                        copyModel
                    )
                ]
            ]
        , div [ class "card-specs" ]
            [ div [ class "spec-col context" ]
                [ span [ class "spec-label" ] [ text "Context" ]
                , span [ class "spec-value" ] [ text (Format.tokens model.contextWindow) ]
                , span [ class "spec-label" ] [ text "Max out" ]
                , span [ class "spec-value" ] [ text (Format.tokens model.defaultMaxTokens) ]
                ]
            , div [ class "spec-col costs" ]
                [ span [ class "spec-label" ] [ text "Costs" ]
                , costRow "Input" (Format.price model.pricing.input ++ "/M")
                , costRow "Output" (Format.price model.pricing.output ++ "/M")
                , case model.pricing.cacheHit of
                    Just n ->
                        costRow "Cache Hit" (Format.price n ++ "/M")

                    Nothing ->
                        text ""
                , case model.pricing.cacheCreate of
                    Just n ->
                        costRow "Cache Write" (Format.price n ++ "/M")

                    Nothing ->
                        text ""
                ]
            , div [ class "spec-col caps" ]
                [ span [ class "spec-label" ] [ text "Capabilities" ]
                , Capabilities.badges model
                ]
            ]
        , cardReason model
        ]


cardReason : Model.Model -> Html msg
cardReason model =
    let
        effort =
            model.reasoning.effortLevels
                |> List.map .display
                |> String.join ", "
    in
    div [ class "card-reason" ]
        ([ span [ class "spec-label" ] [ text "Reasoning" ]
         , span [ class "spec-value" ] [ text (Format.thinking model.reasoning.thinking) ]
         ]
            ++ (if String.isEmpty effort then
                    []

                else
                    [ span [ class "spec-value soft" ] [ text effort ] ]
               )
            ++ (case model.reasoning.defaultEffortLevel of
                    Just level ->
                        [ span [ class "spec-value soft" ] [ text ("Default " ++ level) ] ]

                    Nothing ->
                        []
               )
        )


costRow : String -> String -> Html msg
costRow labelText amount =
    div [ class "cost-row" ]
        [ span [ class "cost-label" ] [ text labelText ]
        , span [ class "cost-amount" ] [ text amount ]
        ]


providerMark : String -> Html msg
providerMark providerId =
    div [ class "mark" ]
        [ img [ Attr.src ("/producer/" ++ Provider.logoFile providerId), Attr.alt "" ] [] ]
