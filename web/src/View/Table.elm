module View.Table exposing (header, view)

import Array exposing (Array)
import Data.Catalog exposing (Entry)
import Data.Provider as Provider
import Format
import Html exposing (Html, code, div, img, span, text)
import Html.Attributes as Attr exposing (attribute, class)
import Html.Keyed
import Html.Lazy
import Logic
import Ui.CopyButton
import View.Capabilities as Capabilities


header : Html msg
header =
    div [ class "catalog-table-head-wrap" ]
        [ div [ class "catalog-table", attribute "role" "presentation" ]
            [ div [ class "catalog-table-row is-head", attribute "role" "row" ]
                [ headerCell [] "Model"
                , headerCell [] "Model ID"
                , headerCell [ class "num" ] "Context"
                , headerCell [ class "num" ] "Input"
                , headerCell [ class "num" ] "Output"
                , headerCell [ class "num" ] "Cache Hit"
                , headerCell [] "Capabilities"
                ]
            ]
        ]


view :
    (Ui.CopyButton.Msg -> msg)
    -> (Maybe String -> msg)
    -> Maybe String
    -> Maybe String
    -> Logic.Slice
    -> Array Entry
    -> Html msg
view onCopy onHoverCap copiedId hoveredCap slice entries =
    let
        shown =
            Logic.sliceEntries slice entries
    in
    div [ class "catalog-table-body-wrap" ]
        [ div [ class "catalog-table", attribute "role" "table", attribute "aria-label" "Models" ]
            [ spacer slice.top
            , Html.Keyed.node "div"
                [ class "catalog-table-body", attribute "role" "rowgroup" ]
                (List.map
                    (\entry ->
                        ( entry.key
                        , Html.Lazy.lazy5 rowView
                            onCopy
                            onHoverCap
                            (copiedId == Just entry.model.id)
                            (hoveredCap == Just entry.key)
                            entry
                        )
                    )
                    shown
                )
            , spacer slice.bottom
            ]
        ]


spacer : Float -> Html msg
spacer height =
    div
        [ class "catalog-spacer"
        , attribute "aria-hidden" "true"
        , Attr.style "height" (String.fromFloat (max 0 height) ++ "px")
        ]
        []


headerCell : List (Html.Attribute msg) -> String -> Html msg
headerCell attrs label =
    div ([ class "catalog-table-cell", attribute "role" "columnheader" ] ++ attrs)
        [ text label ]


rowView :
    (Ui.CopyButton.Msg -> msg)
    -> (Maybe String -> msg)
    -> Bool
    -> Bool
    -> Entry
    -> Html msg
rowView onCopy onHoverCap isCopied isHovered entry =
    let
        model =
            entry.model

        copyModel =
            if isCopied then
                { copied = Just model.id }

            else
                { copied = Nothing }
    in
    div [ class "catalog-table-row", attribute "role" "row" ]
        [ div [ class "catalog-table-cell", attribute "role" "cell" ]
            [ div [ class "model-cell" ]
                [ providerMark entry.providerId
                , div [ class "heading" ]
                    [ span [ class "name" ] [ text model.name ]
                    , span [ class "lab" ] [ text entry.providerName ]
                    ]
                ]
            ]
        , div [ class "catalog-table-cell", attribute "role" "cell" ]
            [ div [ class "id-cell" ]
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
            ]
        , div [ class "catalog-table-cell num", attribute "role" "cell" ]
            [ text (Format.tokens model.contextWindow) ]
        , div [ class "catalog-table-cell num", attribute "role" "cell" ]
            [ text (Format.price model.pricing.input ++ "/M") ]
        , div [ class "catalog-table-cell num", attribute "role" "cell" ]
            [ text (Format.price model.pricing.output ++ "/M") ]
        , div [ class "catalog-table-cell num", attribute "role" "cell" ]
            [ text (maybePrice model.pricing.cacheHit) ]
        , div [ class "catalog-table-cell caps-cell", attribute "role" "cell" ]
            [ Capabilities.strip
                { showTip = isHovered
                , onEnter = onHoverCap (Just entry.key)
                , onLeave = onHoverCap Nothing
                }
                model
            ]
        ]


providerMark : String -> Html msg
providerMark providerId =
    div [ class "mark" ]
        [ img [ Attr.src ("/producer/" ++ Provider.logoFile providerId), Attr.alt "" ] [] ]


maybePrice : Maybe Float -> String
maybePrice value =
    case value of
        Just n ->
            Format.price n ++ "/M"

        Nothing ->
            "—"
