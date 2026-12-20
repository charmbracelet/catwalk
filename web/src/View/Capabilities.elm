module View.Capabilities exposing (audioIcon, badges, strip)

import Data.Model as Model
import Html exposing (Html, div, span, text)
import Html.Attributes as Attr exposing (attribute, class, classList)
import Html.Events
import Svg exposing (path, svg)
import Svg.Attributes as SvgAttr
import Ui.Icon


type ReasonMode
    = NoReasoning
    | AlwaysOn
    | ToggleOnly
    | Levels


reasonMode : Model.Model -> ReasonMode
reasonMode model =
    if model.reasoning.thinking == Model.Always then
        AlwaysOn

    else if not (List.isEmpty model.reasoning.effortLevels) then
        Levels

    else if Model.canReason model then
        ToggleOnly

    else
        NoReasoning


strip :
    { showTip : Bool
    , onEnter : msg
    , onLeave : msg
    }
    -> Model.Model
    -> Html msg
strip cfg model =
    let
        mode =
            reasonMode model

        glyphs =
            List.filterMap identity
                [ if model.capabilities.vision then
                    Just (capGlyph (Ui.Icon.view Ui.Icon.Vision))

                  else
                    Nothing
                , if model.capabilities.audio then
                    Just (capGlyph audioIcon)

                  else
                    Nothing
                , if mode /= NoReasoning then
                    Just (capGlyph (Ui.Icon.view Ui.Icon.Reasoning))

                  else
                    Nothing
                ]
    in
    if List.isEmpty glyphs then
        span [ class "none-mark", attribute "aria-label" "No capabilities" ]
            [ text "—" ]

    else
        span
            [ class "cap-group"
            , Attr.tabindex 0
            , attribute "role" "img"
            , attribute "aria-label" (capSummary mode model)
            , Html.Events.onMouseEnter cfg.onEnter
            , Html.Events.onMouseLeave cfg.onLeave
            , Html.Events.onFocus cfg.onEnter
            , Html.Events.onBlur cfg.onLeave
            ]
            (if cfg.showTip then
                glyphs ++ [ capTip mode model ]

             else
                glyphs
            )


badges : Model.Model -> Html msg
badges model =
    let
        items =
            List.filterMap identity
                [ if model.capabilities.vision then
                    Just (capBadge "Vision" (Ui.Icon.view Ui.Icon.Vision))

                  else
                    Nothing
                , if model.capabilities.audio then
                    Just (capBadge "Audio" audioIcon)

                  else
                    Nothing
                , if Model.canReason model then
                    Just (capBadge "Reasoning" (Ui.Icon.view Ui.Icon.Reasoning))

                  else
                    Nothing
                ]
    in
    if List.isEmpty items then
        span [ class "none-mark", attribute "aria-label" "No capabilities" ]
            [ text "—" ]

    else
        div [ class "badges" ] items


capGlyph : Html Never -> Html msg
capGlyph icon =
    span [ class "cap-ic", attribute "aria-hidden" "true" ]
        [ Html.map never icon ]


capBadge : String -> Html Never -> Html msg
capBadge name icon =
    span
        [ class ("cap " ++ String.toLower name)
        , attribute "title" name
        , attribute "role" "img"
        , attribute "aria-label" name
        ]
        [ Html.map never icon ]


capTip : ReasonMode -> Model.Model -> Html msg
capTip mode model =
    div [ class "cap-tip", attribute "aria-hidden" "true" ]
        [ span [ class "cap-tip-title" ] [ text "Capabilities" ]
        , capSection "Input"
            [ capRow model.capabilities.vision "Vision" (Ui.Icon.view Ui.Icon.Vision) Nothing
            , capRow model.capabilities.audio "Audio" audioIcon Nothing
            ]
        , capSection "Features"
            [ capRow
                (mode /= NoReasoning)
                "Reasoning"
                (Ui.Icon.view Ui.Icon.Reasoning)
                (if mode == NoReasoning then
                    Nothing

                 else
                    Just (reasonDetail mode model)
                )
            ]
        ]


capSection : String -> List (Html msg) -> Html msg
capSection label rows =
    div [ class "cap-tip-sec" ]
        (span [ class "cap-tip-sec-label" ] [ text label ]
            :: rows
        )


capRow : Bool -> String -> Html Never -> Maybe (Html msg) -> Html msg
capRow supported label icon detail =
    div
        [ classList
            [ ( "cap-row", True )
            , ( "off", not supported )
            ]
        ]
        [ span [ class "cap-row-ic" ] [ Html.map never icon ]
        , div [ class "cap-row-body" ]
            ([ span [ class "cap-row-name" ] [ text label ] ]
                ++ Maybe.withDefault [] (Maybe.map List.singleton detail)
            )
        ]


reasonDetail : ReasonMode -> Model.Model -> Html msg
reasonDetail mode model =
    let
        levels =
            model.reasoning.effortLevels
    in
    div [ class "cap-reason" ]
        ([ span [ class "cap-reason-head" ] [ text (modeTitle mode) ] ]
            ++ Maybe.withDefault []
                (Maybe.map
                    (\line -> [ span [ class "cap-reason-line" ] [ text line ] ])
                    (modeLine mode)
                )
            ++ (if List.isEmpty levels then
                    []

                else
                    [ div [ class "cap-reason-levels" ]
                        (List.map (levelChip model.reasoning.defaultEffortLevel) levels)
                    ]
               )
        )


capSummary : ReasonMode -> Model.Model -> String
capSummary mode model =
    [ if model.capabilities.vision then
        Just "vision"

      else
        Nothing
    , if model.capabilities.audio then
        Just "audio"

      else
        Nothing
    , if mode == NoReasoning then
        Nothing

      else
        Just ("reasoning, " ++ String.toLower (modeTitle mode))
    ]
        |> List.filterMap identity
        |> String.join ", "
        |> (\list ->
                if String.isEmpty list then
                    "No capabilities"

                else
                    "Capabilities: " ++ list
           )


modeTitle : ReasonMode -> String
modeTitle mode =
    case mode of
        AlwaysOn ->
            "Always on"

        ToggleOnly ->
            "Toggleable"

        Levels ->
            "Effort levels"

        NoReasoning ->
            "No reasoning"


modeLine : ReasonMode -> Maybe String
modeLine mode =
    case mode of
        AlwaysOn ->
            Just "Reasoning runs on every request and cannot be turned off."

        ToggleOnly ->
            Just "Reasoning can be turned on or off per request."

        _ ->
            Nothing


levelChip : Maybe String -> Model.EffortLevel -> Html msg
levelChip default level =
    span
        [ classList
            [ ( "lvl", True )
            , ( "is-default", Just level.value == default )
            ]
        ]
        [ text level.display ]


audioIcon : Html msg
audioIcon =
    svg
        [ SvgAttr.width "16"
        , SvgAttr.height "16"
        , SvgAttr.viewBox "0 0 24 24"
        , SvgAttr.fill "none"
        , attribute "aria-hidden" "true"
        ]
        [ path
            [ SvgAttr.d "M3 10v4h4l5 4V6L7 10H3z"
            , SvgAttr.stroke "currentColor"
            , SvgAttr.strokeWidth "1.5"
            , SvgAttr.strokeLinecap "round"
            , SvgAttr.strokeLinejoin "round"
            ]
            []
        , path
            [ SvgAttr.d "M16.5 8.5a5 5 0 0 1 0 7"
            , SvgAttr.stroke "currentColor"
            , SvgAttr.strokeWidth "1.5"
            , SvgAttr.strokeLinecap "round"
            ]
            []
        ]
