module View.Page exposing (Config, audioIcon, view)

import Data.Catalog as Catalog exposing (Entry)
import Data.Model as Model
import Data.Provider as Provider exposing (Provider)
import Dict exposing (Dict)
import Format
import Html exposing (Html, a, article, code, div, h1, header, img, input, label, main_, p, span, text)
import Html.Attributes as Attr exposing (attribute, class, classList, href, id)
import Html.Events
import Html.Keyed
import Json.Decode as Decode
import Logic
import Regex
import Svg exposing (path, svg)
import Svg.Attributes as SvgAttr
import Ui.Banner
import Ui.Button
import Ui.CopyButton
import Ui.Dropdown
import Ui.Empty
import Ui.Icon
import Ui.SearchBox
import Ui.Stat
import Ui.Tabs
import View.ThemeToggle as ThemeToggle


type alias Config msg =
    { logos : Dict String String
    , query : String
    , provider : String
    , providerOpen : Bool
    , providerFlip : Bool
    , providerSearch : String
    , vision : Bool
    , audio : Bool
    , reasoning : Bool
    , sortTabs : Ui.Tabs.Model Logic.Sort
    , layoutTabs : Ui.Tabs.Model Logic.Layout
    , themeTabs : Ui.Tabs.Model Logic.Theme
    , copy : Ui.CopyButton.Model
    , catalog : Catalog.Remote
    , bannerDismissed : Bool
    , findOpen : Bool
    , findQuery : String
    , findIndex : Int
    , findCase : Bool
    , findWord : Bool
    , scrollTop : Float
    , viewport : { width : Float, height : Float }
    , tableY : Float
    , tableH : Float
    , catalogTop : Float
    , sticky : Float
    , onQuery : String -> msg
    , onClearQuery : msg
    , onToggleProvider : msg
    , onSelectProvider : String -> msg
    , onProviderSearch : String -> msg
    , onClearProviderSearch : msg
    , onToggleVision : msg
    , onToggleAudio : msg
    , onToggleReasoning : msg
    , onSortTabs : Ui.Tabs.Msg Logic.Sort -> msg
    , onLayoutTabs : Ui.Tabs.Msg Logic.Layout -> msg
    , onThemeTabs : Ui.Tabs.Msg Logic.Theme -> msg
    , onCopy : Ui.CopyButton.Msg -> msg
    , onDismissBanner : msg
    , onFindQuery : String -> msg
    , onClearFind : msg
    , onFindNext : msg
    , onFindPrev : msg
    , onToggleFindCase : msg
    , onToggleFindWord : msg
    , onCloseFind : msg
    , onNoOp : msg
    }


view : Config msg -> Html msg
view config =
    div
        [ class "home-landing"
        , attribute "style" ("--sticky-h:" ++ String.fromFloat config.sticky ++ "px")
        ]
        [ skipLink
        , siteHeader config
        , hero config
        , banner config
        , div [ class "catalog-sticky" ]
            [ toolbars config
            ]
        , main_ [ id "catalog" ]
            [ catalogView config ]
        , div
            [ classList
                [ ( "edge-fade", True )
                , ( "top", True )
                , ( "visible"
                  , config.layoutTabs.active
                        == Logic.Grid
                        && config.scrollTop
                        > config.catalogTop
                        - config.sticky
                        + 4
                  )
                ]
            , attribute "aria-hidden" "true"
            , Attr.style "top" (String.fromFloat config.sticky ++ "px")
            ]
            []
        , div [ class "edge-fade bottom", attribute "aria-hidden" "true" ] []
        , findOverlay config
        ]


skipLink : Html msg
skipLink =
    a [ class "skip-link", href "#catalog" ] [ text "Skip to catalog" ]


siteHeader : Config msg -> Html msg
siteHeader config =
    header [ class "site-header" ]
        [ a [ class "brand", href "/" ]
            [ img [ class "logo logo-dark", Attr.src "/logo_dark.svg", Attr.alt "Catwalk" ] []
            , img [ class "logo logo-light", Attr.src "/logo_light.svg", Attr.alt "Catwalk" ] []
            ]
        , Html.map config.onThemeTabs
            (ThemeToggle.view identity config.themeTabs.active)
        ]


hero : Config msg -> Html msg
hero config =
    let
        stats =
            case config.catalog of
                Catalog.Loaded providers ->
                    Catalog.counts providers

                Catalog.Failed _ ->
                    { providers = 0, models = 0, vision = 0, reasoning = 0, audio = 0 }
    in
    div [ class "hero" ]
        [ h1 [] [ text "Crush-compatible models" ]
        , p [ class "lede" ]
            [ text "Pricing, context, reasoning, vision, and audio from every provider Catwalk knows." ]
        , div [ class "stats" ]
            [ Ui.Stat.view { value = Format.count stats.providers, caption = Just "providers", attributes = [] }
            , Ui.Stat.view { value = Format.count stats.models, caption = Just "models", attributes = [] }
            , Ui.Stat.view { value = Format.count stats.vision, caption = Just "vision", attributes = [] }
            , Ui.Stat.view { value = Format.count stats.reasoning, caption = Just "reasoning", attributes = [] }
            , Ui.Stat.view { value = Format.count stats.audio, caption = Just "audio", attributes = [] }
            ]
        ]


toolbars : Config msg -> Html msg
toolbars config =
    div []
        [ div [ class "toolbar" ]
            [ Ui.SearchBox.view
                { id = "catalog-search"
                , value = config.query
                , placeholder = "Search models"
                , onInput = config.onQuery
                , onClear = config.onClearQuery
                , size = Ui.SearchBox.Compact
                , attributes = []
                }
            , div [ class "view-controls" ]
                [ Html.map config.onLayoutTabs
                    (Ui.Tabs.view
                        { choices =
                            [ { label = "List", icon = Just (Ui.Icon.view Ui.Icon.List), value = Logic.List }
                            , { label = "Grid", icon = Just (Ui.Icon.view Ui.Icon.Table), value = Logic.Grid }
                            ]
                        , size = Ui.Tabs.Compact
                        , attributes = []
                        }
                        config.layoutTabs
                    )
                , providerMenu config
                ]
            ]
        , div [ class "toolbar" ]
            [ div [ class "actions" ]
                [ Html.map config.onSortTabs
                    (Ui.Tabs.view
                        { choices =
                            [ { label = "Default", icon = Nothing, value = Logic.Default }
                            , { label = "Name", icon = Nothing, value = Logic.Name }
                            , { label = "Price", icon = Nothing, value = Logic.Price }
                            , { label = "Context", icon = Nothing, value = Logic.Context }
                            , { label = "Provider", icon = Nothing, value = Logic.Provider }
                            ]
                        , size = Ui.Tabs.Compact
                        , attributes = []
                        }
                        config.sortTabs
                    )
                ]
            , div [ class "toggles" ]
                [ capCheck "vision" "Vision" config.vision (Ui.Icon.view Ui.Icon.Vision) config.onToggleVision
                , capCheck "audio" "Audio" config.audio audioIcon config.onToggleAudio
                , capCheck "reasoning" "Reasoning" config.reasoning (Ui.Icon.view Ui.Icon.Reasoning) config.onToggleReasoning
                ]
            ]
        ]


capCheck : String -> String -> Bool -> Html Never -> msg -> Html msg
capCheck id labelText checked icon onToggle =
    label [ class "cap-check", Attr.for ("filter-" ++ id) ]
        [ input
            [ Attr.type_ "checkbox"
            , Attr.id ("filter-" ++ id)
            , Attr.checked checked
            , Html.Events.onClick onToggle
            ]
            []
        , Html.map never icon
        , span [] [ text labelText ]
        ]


providerMenu : Config msg -> Html msg
providerMenu config =
    let
        options =
            Ui.Dropdown.option "All providers" ""
                :: (loadedProviders config
                        |> List.sortBy (\provider -> String.toLower provider.name)
                        |> List.map (\provider -> Ui.Dropdown.option provider.name provider.id)
                   )
    in
    Ui.Dropdown.view
        { options = options
        , selected = config.provider
        , trigger = "All providers"
        , open = config.providerOpen
        , flip = config.providerFlip
        , id = "provider-menu"
        , onToggle = config.onToggleProvider
        , onSelect = config.onSelectProvider
        , search =
            Just
                { query = config.providerSearch
                , placeholder = "Filter providers"
                , onInput = config.onProviderSearch
                , onClear = config.onClearProviderSearch
                }
        , action = Nothing
        , compact = True
        , triggerIcon = Nothing
        , attributes = []
        }


banner : Config msg -> Html msg
banner config =
    case config.catalog of
        Catalog.Failed message ->
            if config.bannerDismissed then
                text ""

            else
                Ui.Banner.view
                    { kind = Ui.Banner.Destructive
                    , title = "Catalog unavailable"
                    , body = message
                    , action = Nothing
                    , onDismiss = Just config.onDismissBanner
                    , attributes = []
                    }

        Catalog.Loaded _ ->
            text ""


catalogView : Config msg -> Html msg
catalogView config =
    case config.catalog of
        Catalog.Failed _ ->
            div [ class "catalog-empty" ] [ Ui.Empty.text "Unable to load the catalog." ]

        Catalog.Loaded _ ->
            let
                entries =
                    visible config
            in
            div [ class "catalog-scroll" ]
                [ if List.isEmpty entries then
                    div [ class "catalog-empty" ]
                        [ Ui.Empty.text "No models match. Clear search or turn off a filter." ]

                  else
                    virtualList config entries
                ]


virtualList : Config msg -> List Entry -> Html msg
virtualList config entries =
    let
        local =
            max 0 (config.scrollTop + config.sticky - config.catalogTop)

        viewport =
            config.viewport

        slice =
            Logic.visibleSlice config.layoutTabs.active viewport local (List.length entries)

        shown =
            entries
                |> List.drop slice.start
                |> List.take (slice.end - slice.start)

        hitKey =
            findHitKey config entries
    in
    case config.layoutTabs.active of
        Logic.Grid ->
            div [ class "catalog-virtual" ]
                [ spacer slice.top
                , Html.Keyed.node "div"
                    [ class "catalog-grid" ]
                    (List.map (\entry -> ( entry.key, card config hitKey entry )) shown)
                , spacer slice.bottom
                ]

        Logic.List ->
            div [ class "table-shell" ]
                [ div
                    [ class "table-head"
                    , id "models-head"
                    , attribute "aria-hidden" "true"
                    ]
                    [ Html.table [ class "models-table" ]
                        [ listColumns
                        , Html.thead [] [ listHeaderRow ]
                        ]
                    ]
                , div [ class "table-wrap", id "models-scroll" ]
                    [ Html.table [ class "models-table" ]
                        [ listColumns
                        , Html.thead [ class "sr-only" ] [ listHeaderRow ]
                        , Html.Keyed.node "tbody"
                            []
                            ([ ( "spacer-top", spacerRow slice.top ) ]
                                ++ List.map (\entry -> ( entry.key, listRow config hitKey entry )) shown
                                ++ [ ( "spacer-bottom", spacerRow slice.bottom ) ]
                            )
                        ]
                    ]
                ]


listColumns : Html msg
listColumns =
    Html.colgroup []
        [ Html.col [ class "col-model" ] []
        , Html.col [ class "col-id" ] []
        , Html.col [ class "col-context" ] []
        , Html.col [ class "col-input" ] []
        , Html.col [ class "col-output" ] []
        , Html.col [ class "col-cache" ] []
        , Html.col [ class "col-caps" ] []
        ]


listHeaderRow : Html msg
listHeaderRow =
    Html.tr []
        [ Html.th [] [ text "Model" ]
        , Html.th [] [ text "Model ID" ]
        , Html.th [ class "num" ] [ text "Context" ]
        , Html.th [ class "num" ] [ text "Input" ]
        , Html.th [ class "num" ] [ text "Output" ]
        , Html.th [ class "num" ] [ text "Cache Hit" ]
        , Html.th [] [ text "Capabilities" ]
        ]


spacerRow : Float -> Html msg
spacerRow height =
    Html.tr [ class "catalog-spacer-row", attribute "aria-hidden" "true" ]
        [ Html.td
            [ Attr.colspan 7
            , Attr.style "height" (String.fromFloat height ++ "px")
            , Attr.style "padding" "0"
            , Attr.style "border" "0"
            ]
            []
        ]


spacer : Float -> Html msg
spacer height =
    div
        [ class "catalog-spacer"
        , Attr.style "height" (String.fromFloat height ++ "px")
        ]
        []


findHitKey : Config msg -> List Entry -> Maybe String
findHitKey config entries =
    if not config.findOpen then
        Nothing

    else
        Logic.findMatches (findOptions config) config.findQuery entries
            |> List.drop config.findIndex
            |> List.head
            |> Maybe.andThen (\i -> List.head (List.drop i entries))
            |> Maybe.map .key


findOverlay : Config msg -> Html msg
findOverlay config =
    if not config.findOpen then
        text ""

    else
        let
            matches =
                List.length (Logic.findMatches (findOptions config) config.findQuery (visible config))

            status =
                if String.isEmpty (String.trim config.findQuery) then
                    ""

                else if matches == 0 then
                    "0 of 0"

                else
                    String.fromInt (config.findIndex + 1) ++ " of " ++ String.fromInt matches
        in
        div
            [ class "find-overlay"
            , attribute "role" "dialog"
            , attribute "aria-modal" "true"
            , attribute "aria-label" "Find in catalog"
            , Html.Events.preventDefaultOn "keydown" (findKeyDecoder config)
            ]
            [ Ui.SearchBox.view
                { id = "catalog-find"
                , value = config.findQuery
                , placeholder = "Find in catalog"
                , onInput = config.onFindQuery
                , onClear = config.onClearFind
                , size = Ui.SearchBox.Compact
                , attributes = []
                }
            , p [ class "find-status", attribute "role" "status" ] [ text status ]
            , div [ class "find-opts" ]
                [ findToggle "Aa" "Match case" config.findCase config.onToggleFindCase
                , findToggle "Word" "Whole word" config.findWord config.onToggleFindWord
                ]
            , div [ class "find-nav" ]
                [ Ui.Button.view
                    { label = "Prev"
                    , variant = Ui.Button.Ghost
                    , size = Ui.Button.Compact
                    , wide = False
                    , disabled = False
                    , busy = Nothing
                    , icon = Nothing
                    , onClick = config.onFindPrev
                    , attributes = []
                    }
                , Ui.Button.view
                    { label = "Next"
                    , variant = Ui.Button.Ghost
                    , size = Ui.Button.Compact
                    , wide = False
                    , disabled = False
                    , busy = Nothing
                    , icon = Nothing
                    , onClick = config.onFindNext
                    , attributes = []
                    }
                ]
            ]


findToggle : String -> String -> Bool -> msg -> Html msg
findToggle label tip pressed onClick =
    Ui.Button.view
        { label = label
        , variant =
            if pressed then
                Ui.Button.Primary

            else
                Ui.Button.Ghost
        , size = Ui.Button.Compact
        , wide = False
        , disabled = False
        , busy = Nothing
        , icon = Nothing
        , onClick = onClick
        , attributes =
            [ attribute "aria-pressed"
                (if pressed then
                    "true"

                 else
                    "false"
                )
            , attribute "title" tip
            ]
        }


findOptions : Config msg -> Logic.FindOptions
findOptions config =
    { caseSensitive = config.findCase
    , wholeWord = config.findWord
    }


hl : Config msg -> String -> List (Html msg)
hl config source =
    if not config.findOpen then
        [ text source ]

    else
        case Logic.findRegex (findOptions config) config.findQuery of
            Nothing ->
                [ text source ]

            Just regex ->
                let
                    step match ( pos, acc ) =
                        ( match.index + String.length match.match
                        , acc
                            ++ [ text (String.slice pos match.index source)
                               , Html.mark [ class "find-mark" ] [ text match.match ]
                               ]
                        )

                    ( end, parts ) =
                        List.foldl step ( 0, [] ) (Regex.find regex source)
                in
                parts ++ [ text (String.dropLeft end source) ]


findKeyDecoder : Config msg -> Decode.Decoder ( msg, Bool )
findKeyDecoder config =
    Decode.map2 Tuple.pair
        (Decode.field "key" Decode.string)
        (Decode.field "shiftKey" Decode.bool)
        |> Decode.andThen
            (\( key, shift ) ->
                if key == "Enter" then
                    Decode.succeed
                        ( if shift then
                            config.onFindPrev

                          else
                            config.onFindNext
                        , True
                        )

                else
                    Decode.fail "not find key"
            )


card : Config msg -> Maybe String -> Entry -> Html msg
card config hitKey entry =
    let
        model =
            entry.model
    in
    article
        [ classList
            [ ( "model-card", True )
            , ( "is-find-hit", hitKey == Just entry.key )
            ]
        ]
        [ div [ class "model-head" ]
            [ mark config entry.provider
            , div [ class "model-body" ]
                [ p [ class "model-name" ] (hl config model.name)
                , p [ class "model-provider" ] (hl config entry.provider.name)
                ]
            ]
        , div [ class "id-row" ]
            [ code [] (hl config model.id)
            , copyControl config model.id
            ]
        , div [ class "card-specs" ]
            [ div [ class "spec-col context" ]
                [ span [ class "spec-label" ] [ text "Context" ]
                , span [ class "spec-value" ] (hl config (Format.tokens model.contextWindow))
                , span [ class "spec-label" ] [ text "Max out" ]
                , span [ class "spec-value" ] (hl config (Format.tokens model.defaultMaxTokens))
                ]
            , div [ class "spec-col costs" ]
                [ span [ class "spec-label" ] [ text "Costs" ]
                , costRow config "Input" (Format.price model.pricing.input ++ "/M")
                , costRow config "Output" (Format.price model.pricing.output ++ "/M")
                , case model.pricing.cacheHit of
                    Just n ->
                        costRow config "Cache Hit" (Format.price n ++ "/M")

                    Nothing ->
                        text ""
                , case model.pricing.cacheCreate of
                    Just n ->
                        costRow config "Cache Write" (Format.price n ++ "/M")

                    Nothing ->
                        text ""
                ]
            , div [ class "spec-col caps" ]
                [ span [ class "spec-label" ] [ text "Capabilities" ]
                , div [ class "badges" ]
                    (List.filterMap identity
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
                    )
                ]
            ]
        , cardReason config model
        ]


cardReason : Config msg -> Model.Model -> Html msg
cardReason config model =
    let
        effort =
            model.reasoning.effortLevels
                |> List.map .display
                |> String.join ", "
    in
    div [ class "card-reason" ]
        ([ span [ class "spec-label" ] [ text "Reasoning" ]
         , span [ class "spec-value" ] (hl config (Format.thinking model.reasoning.thinking))
         ]
            ++ (case nonEmpty effort of
                    Just levels ->
                        [ span [ class "spec-value soft" ] (hl config levels) ]

                    Nothing ->
                        []
               )
            ++ (case model.reasoning.defaultEffortLevel of
                    Just level ->
                        [ span [ class "spec-value soft" ] (hl config ("Default " ++ level)) ]

                    Nothing ->
                        []
               )
        )


listRow : Config msg -> Maybe String -> Entry -> Html msg
listRow config hitKey entry =
    let
        model =
            entry.model
    in
    Html.tr
        [ classList
            [ ( "table-row", True )
            , ( "is-find-hit", hitKey == Just entry.key )
            ]
        ]
        [ Html.td []
            [ div [ class "model-cell" ]
                [ mark config entry.provider
                , div [ class "heading" ]
                    [ span [ class "name" ] (hl config model.name)
                    , span [ class "lab" ] (hl config entry.provider.name)
                    ]
                ]
            ]
        , Html.td []
            [ div [ class "id-cell" ]
                [ code [] (hl config model.id)
                , copyControl config model.id
                ]
            ]
        , Html.td [ class "num" ] (hl config (Format.tokens model.contextWindow))
        , Html.td [ class "num" ] (hl config (Format.price model.pricing.input ++ "/M"))
        , Html.td [ class "num" ] (hl config (Format.price model.pricing.output ++ "/M"))
        , Html.td [ class "num" ] (hl config (maybePrice model.pricing.cacheHit))
        , Html.td [ class "caps-cell" ]
            [ div [ class "badges" ]
                (List.filterMap identity
                    [ if Model.canReason model then
                        Just (capBadge "Reasoning" (Ui.Icon.view Ui.Icon.Reasoning))

                      else
                        Nothing
                    , if model.capabilities.vision then
                        Just (capBadge "Vision" (Ui.Icon.view Ui.Icon.Vision))

                      else
                        Nothing
                    , if model.capabilities.audio then
                        Just (capBadge "Audio" audioIcon)

                      else
                        Nothing
                    ]
                )
            ]
        ]


capBadge : String -> Html Never -> Html msg
capBadge name icon =
    span
        [ class ("cap " ++ String.toLower name)
        , attribute "data-tip" name
        , attribute "role" "img"
        , attribute "aria-label" name
        ]
        [ Html.map never icon ]


maybePrice : Maybe Float -> String
maybePrice value =
    case value of
        Just n ->
            Format.price n ++ "/M"

        Nothing ->
            "—"


costRow : Config msg -> String -> String -> Html msg
costRow config labelText amount =
    div [ class "cost-row" ]
        [ span [ class "cost-label" ] [ text labelText ]
        , span [ class "cost-amount" ] (hl config amount)
        ]


copyControl : Config msg -> String -> Html msg
copyControl config modelId =
    div [ class "model-copy" ]
        [ Html.map config.onCopy
            (Ui.CopyButton.view
                { text = modelId
                , label = "Copy model id"
                , attributes = []
                }
                config.copy
            )
        ]


mark : Config msg -> Provider -> Html msg
mark config provider =
    div [ class "mark" ]
        [ case Dict.get (Provider.logoSlug provider.id) config.logos of
            Just url ->
                img [ Attr.src url, Attr.alt "" ] []

            Nothing ->
                text ""
        ]


nonEmpty : String -> Maybe String
nonEmpty value =
    if String.isEmpty value then
        Nothing

    else
        Just value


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


visible : Config msg -> List Entry
visible config =
    case config.catalog of
        Catalog.Loaded providers ->
            Catalog.flatten providers
                |> Logic.filter
                    { query = config.query
                    , provider = config.provider
                    , vision = config.vision
                    , audio = config.audio
                    , reasoning = config.reasoning
                    }
                |> Logic.sortEntries config.sortTabs.active

        Catalog.Failed _ ->
            []


loadedProviders : Config msg -> List Provider
loadedProviders config =
    case config.catalog of
        Catalog.Loaded providers ->
            providers

        Catalog.Failed _ ->
            []
