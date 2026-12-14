module View.Page exposing (Config, audioIcon, view)

import Data.Catalog as Catalog exposing (Entry)
import Data.Model as Model
import Data.Provider as Provider exposing (Provider)
import Format
import Html exposing (Html, a, article, code, div, h1, header, img, input, label, main_, nav, p, span, text)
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
    { query : String
    , provider : String
    , providerOpen : Bool
    , providerFlip : Bool
    , providerSearch : String
    , vision : Bool
    , audio : Bool
    , reasoning : Bool
    , sort : Logic.Sort
    , layoutTabs : Ui.Tabs.Model Logic.Layout
    , themeButton : Logic.Theme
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
    , onSortColumn : Logic.SortColumn -> msg
    , onLayoutTabs : Ui.Tabs.Msg Logic.Layout -> msg
    , onThemeButton : Logic.Theme -> msg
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
        , div [ class "header-right" ]
            [ nav [ class "header-links", attribute "aria-label" "Project links" ]
                [ externalLink "Crush" "https://charm.land/crush"
                , externalLink "Hyper" "https://hyper.charm.land"
                , externalLink "Catwalk" "https://charm.land/catwalk"
                , externalLink "Charm" "https://charm.land"
                , externalLink "API" "/v3/providers"
                ]
            , ThemeToggle.view config.onThemeButton config.themeButton
            ]
        ]


externalLink : String -> String -> Html msg
externalLink name url =
    a
        [ class "external-link"
        , href url
        , attribute "target" "_blank"
        , attribute "rel" "noopener noreferrer"
        ]
        [ text name ]


hero : Config msg -> Html msg
hero config =
    let
        stats =
            Catalog.counts (Catalog.providersOf config.catalog)
    in
    div [ class "hero" ]
        [ h1 [] [ text "Crush-compatible models" ]
        , p [ class "lede" ]
            [ heroLink "Catwalk" "https://charm.land/catwalk"
            , text " is the model catalog behind "
            , heroLink "Crush" "https://charm.land/crush"
            , text " and "
            , span [ class "nowrap" ]
                [ heroLink "Hyper Inference" "https://hyper.charm.land"
                , text ","
                ]
            , text " built by "
            , span [ class "nowrap" ]
                [ heroLink "Charm" "https://charm.land"
                , text "."
                ]
            , text " Explore all available models below or on the "
            , span [ class "nowrap" ]
                [ heroLink "API" "/v3/providers"
                , text ","
                ]
            , text " or check its "
            , span [ class "nowrap" ]
                [ heroLink "source code on GitHub" "https://github.com/charmbracelet/catwalk"
                , text "."
                ]
            ]
        , div [ class "stats" ]
            [ Ui.Stat.view { value = Format.count stats.providers, caption = Just "providers", attributes = [] }
            , Ui.Stat.view { value = Format.count stats.models, caption = Just "models", attributes = [] }
            ]
        ]


heroLink : String -> String -> Html msg
heroLink name url =
    a
        [ class "hero-link"
        , href url
        , attribute "target" "_blank"
        , attribute "rel" "noopener noreferrer"
        ]
        [ text name
        , Html.map never externalLinkGlyph
        ]


externalLinkGlyph : Html Never
externalLinkGlyph =
    Html.span [ class "hero-link-icon", attribute "aria-hidden" "true" ]
        [ Ui.Icon.view Ui.Icon.ExternalLink ]


toolbars : Config msg -> Html msg
toolbars config =
    div [ class "toolbar" ]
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
            [ div [ class "toggles" ]
                [ capCheck "vision" "Vision" config.vision (Ui.Icon.view Ui.Icon.Vision) config.onToggleVision
                , capCheck "audio" "Audio" config.audio audioIcon config.onToggleAudio
                , capCheck "reasoning" "Reasoning" config.reasoning (Ui.Icon.view Ui.Icon.Reasoning) config.onToggleReasoning
                ]
            , Html.map config.onLayoutTabs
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
            Ui.Dropdown.optionWithIcon allProvidersIcon "All providers" ""
                :: (loadedProviders config
                        |> List.sortBy (\provider -> String.toLower provider.name)
                        |> List.map
                            (\provider ->
                                Ui.Dropdown.optionWithIcon
                                    (providerIcon provider)
                                    provider.name
                                    provider.id
                            )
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


allProvidersIcon : Html Never
allProvidersIcon =
    svg
        [ SvgAttr.viewBox "0 0 24 24"
        , SvgAttr.fill "none"
        , SvgAttr.stroke "currentColor"
        , SvgAttr.strokeWidth "2"
        , SvgAttr.strokeLinecap "round"
        , SvgAttr.strokeLinejoin "round"
        ]
        [ path [ SvgAttr.d "M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z" ] [] ]


providerIcon : Provider -> Html Never
providerIcon provider =
    img
        [ Attr.src ("/producer/" ++ Provider.logoFile provider.id)
        , Attr.alt ""
        ]
        []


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

        Catalog.Loading ->
            text ""

        Catalog.Loaded _ ->
            text ""


catalogView : Config msg -> Html msg
catalogView config =
    case config.catalog of
        Catalog.Failed _ ->
            div [ class "catalog-empty" ] [ Ui.Empty.text "Unable to load the catalog." ]

        Catalog.Loading ->
            div [ class "catalog-empty" ] [ Ui.Empty.text "Loading the catalog..." ]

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
                [ Html.table [ class "models-table", id "models-scroll" ]
                    [ listColumns
                    , Html.thead [] [ sortHeaderRow config ]
                    , Html.Keyed.node "tbody"
                        []
                        ([ ( "spacer-top", spacerRow slice.top ) ]
                            ++ List.map (\entry -> ( entry.key, listRow config hitKey entry )) shown
                            ++ [ ( "spacer-bottom", spacerRow slice.bottom ) ]
                        )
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


{-| The table's header row. Sortable columns are buttons that cycle
ascending, descending, then back to the crafted order; the rest are
plain labels.
-}
sortHeaderRow : Config msg -> Html msg
sortHeaderRow config =
    Html.tr []
        [ sortable config Logic.Name [] "Model"
        , plainHeader [] "Model ID"
        , sortable config Logic.Context [ class "num" ] "Context"
        , sortable config Logic.Input [ class "num" ] "Input"
        , sortable config Logic.Output [ class "num" ] "Output"
        , sortable config Logic.CacheHit [ class "num" ] "Cache Hit"
        , plainHeader [] "Capabilities"
        ]


plainHeader : List (Html.Attribute msg) -> String -> Html msg
plainHeader attrs label =
    Html.th attrs [ text label ]


sortable : Config msg -> Logic.SortColumn -> List (Html.Attribute msg) -> String -> Html msg
sortable config column attrs label =
    let
        direction =
            case config.sort of
                Logic.Sorted active dir ->
                    if active == column then
                        Just dir

                    else
                        Nothing

                Logic.Unsorted ->
                    Nothing

        ariaSort =
            case direction of
                Just Logic.Asc ->
                    "ascending"

                Just Logic.Desc ->
                    "descending"

                Nothing ->
                    "none"
    in
    Html.th
        (classList
            [ ( "th-sort", True )
            , ( "is-sorted", direction /= Nothing )
            , ( "is-asc", direction == Just Logic.Asc )
            , ( "is-desc", direction == Just Logic.Desc )
            ]
            :: attribute "aria-sort" ariaSort
            :: attrs
        )
        [ Html.button
            [ class "sort-button"
            , Attr.type_ "button"
            , Html.Events.onClick (config.onSortColumn column)
            , attribute "aria-label" ("Sort by " ++ label)
            ]
            [ span [ class "sort-label" ] [ text label ]
            , span
                [ classList
                    [ ( "sort-icon", True )
                    , ( "idle", direction == Nothing )
                    ]
                , attribute "aria-hidden" "true"
                ]
                [ Ui.Icon.view Ui.Icon.Chevron ]
            ]
        ]


spacerRow : Float -> Html msg
spacerRow height =
    Html.tr [ class "catalog-spacer-row", attribute "aria-hidden" "true" ]
        [ Html.td
            [ Attr.colspan 8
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
            [ mark entry.provider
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
                [ mark entry.provider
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
        , Html.td [ class "caps-cell" ] [ capsCell model ]
        ]


{-| How a model reasons, resolved for the capability card. Mode wins
over levels: a model that is always on and also names levels reads as
untoggleable first, because that is the fact that changes how you call
it.
-}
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


capsCell : Model.Model -> Html msg
capsCell model =
    let
        mode =
            reasonMode model

        glyphs =
            List.filterMap identity
                [ if model.capabilities.vision then
                    Just (capGlyph "Vision" (Ui.Icon.view Ui.Icon.Vision))

                  else
                    Nothing
                , if model.capabilities.audio then
                    Just (capGlyph "Audio" audioIcon)

                  else
                    Nothing
                , if mode /= NoReasoning then
                    Just (capGlyph "Thinking" (Ui.Icon.view Ui.Icon.Reasoning))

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
            ]
            (glyphs ++ [ capTip mode model ])


{-| One glyph in the strip. The name is the accessible label; the visual
detail lives in the hover card.
-}
capGlyph : String -> Html Never -> Html msg
capGlyph name icon =
    span [ class "cap-ic", attribute "aria-hidden" "true" ]
        [ Html.map never icon ]


{-| The hover card. Every capability shows in its group, supported ones
lit and the rest dimmed, so the card reads as the model's full profile.
Reasoning carries the extra detail Catwalk knows: its mode and, when the
model names them, its effort levels.
-}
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


{-| The reasoning detail inside the card: the mode, a one-line
explanation when there is one, and the effort ladder as an inline list
with the default emphasized.
-}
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
                        (List.map
                            (levelChip model.reasoning.defaultEffortLevel)
                            levels
                        )
                    ]
               )
        )


{-| The accessible summary of a model's capabilities, read in place of
the icon strip.
-}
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


{-| One effort level in the inline ladder. The default is emphasized;
the separators between levels are drawn in CSS.
-}
levelChip : Maybe String -> Model.EffortLevel -> Html msg
levelChip default level =
    span
        [ classList
            [ ( "lvl", True )
            , ( "is-default", Just level.value == default )
            ]
        ]
        [ text level.display ]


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


mark : Provider -> Html msg
mark provider =
    div [ class "mark" ]
        [ img [ Attr.src ("/producer/" ++ Provider.logoFile provider.id), Attr.alt "" ] [] ]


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
    Catalog.flatten (Catalog.providersOf config.catalog)
        |> Logic.filter
            { query = config.query
            , provider = config.provider
            , vision = config.vision
            , audio = config.audio
            , reasoning = config.reasoning
            }
        |> Logic.sortEntries config.sort


loadedProviders : Config msg -> List Provider
loadedProviders config =
    Catalog.providersOf config.catalog
