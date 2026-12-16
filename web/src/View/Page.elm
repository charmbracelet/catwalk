module View.Page exposing (Config, view)

import Array exposing (Array)
import Data.Catalog as Catalog exposing (Entry, ProviderInfo)
import Data.Provider as Provider
import Format
import Html exposing (Html, a, div, h1, header, img, input, label, main_, nav, p, span, text)
import Html.Attributes as Attr exposing (attribute, class, href, id)
import Html.Events
import Html.Lazy
import Logic
import Ui.Banner
import Ui.CopyButton
import Ui.Dropdown
import Ui.Empty
import Ui.Icon
import Ui.SearchBox
import Ui.Stat
import Ui.Tabs
import View.Capabilities as Capabilities
import View.Cards as Cards
import View.Table as Table
import View.ThemeToggle as ThemeToggle


type alias Config msg =
    { query : String
    , provider : String
    , providerOpen : Bool
    , providerFlip : Bool
    , providerSearch : String
    , vision : Bool
    , audio : Bool
    , layoutTabs : Ui.Tabs.Model Logic.Layout
    , themeButton : Logic.Theme
    , copy : Ui.CopyButton.Model
    , hoveredCap : Maybe String
    , catalog : Catalog.Remote
    , filtered : Array Entry
    , slice : Logic.Slice
    , bannerDismissed : Bool
    , onQuery : String -> msg
    , onClearQuery : msg
    , onToggleProvider : msg
    , onSelectProvider : String -> msg
    , onProviderSearch : String -> msg
    , onClearProviderSearch : msg
    , onToggleVision : msg
    , onToggleAudio : msg
    , onLayoutTabs : Ui.Tabs.Msg Logic.Layout -> msg
    , onThemeButton : Logic.Theme -> msg
    , onCopy : Ui.CopyButton.Msg -> msg
    , onHoverCap : Maybe String -> msg
    , onDismissBanner : msg
    }


view : Config msg -> Html msg
view config =
    let
        showTableHead =
            case config.catalog of
                Catalog.Loaded _ ->
                    config.layoutTabs.active == Logic.List && not (Array.isEmpty config.filtered)

                _ ->
                    False

        providers =
            Catalog.providersOf config.catalog

        totalModels =
            Array.length (Catalog.entriesOf config.catalog)
    in
    div [ class "home-landing" ]
        [ skipLink
        , Html.Lazy.lazy2 siteHeader config.onThemeButton config.themeButton
        , Html.Lazy.lazy2 hero (List.length providers) totalModels
        , banner config
        , div [ class "catalog-sticky" ]
            [ toolbars config providers
            , if showTableHead then
                Table.header

              else
                text ""
            , if config.layoutTabs.active == Logic.Grid then
                div [ class "edge-fade top", attribute "aria-hidden" "true" ] []

              else
                text ""
            ]
        , main_ [ id "catalog" ]
            [ catalogView config ]
        , div [ class "edge-fade bottom", attribute "aria-hidden" "true" ] []
        ]


skipLink : Html msg
skipLink =
    a [ class "skip-link", href "#catalog" ] [ text "Skip to catalog" ]


siteHeader : (Logic.Theme -> msg) -> Logic.Theme -> Html msg
siteHeader onThemeButton themeButton =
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
                , externalLink "JSON" "/v3/providers"
                ]
            , ThemeToggle.view onThemeButton themeButton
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


hero : Int -> Int -> Html msg
hero providerCount modelCount =
    div [ class "hero" ]
        [ h1 [] [ text "Crush-compatible models" ]
        , p [ class "lede" ]
            [ text "A database of models vetted for compatibility with "
            , heroLink "Crush" "https://charm.land/crush"
            , text ". Also available as "
            , heroLink "JSON" "/v3/providers"
            , text ". "
            , heroLink "Source code" "https://charm.land/catwalk"
            , text "."
            ]
        , div [ class "stats" ]
            [ Ui.Stat.view { value = Format.count providerCount, caption = Just "providers", attributes = [] }
            , Ui.Stat.view { value = Format.count modelCount, caption = Just "models", attributes = [] }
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
        [ text name ]


toolbars : Config msg -> List ProviderInfo -> Html msg
toolbars config providers =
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
                , capCheck "audio" "Audio" config.audio Capabilities.audioIcon config.onToggleAudio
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
            , providerMenu config providers
            ]
        ]


capCheck : String -> String -> Bool -> Html Never -> msg -> Html msg
capCheck capId labelText checked icon onToggle =
    label [ class "cap-check", Attr.for ("filter-" ++ capId) ]
        [ input
            [ Attr.type_ "checkbox"
            , Attr.id ("filter-" ++ capId)
            , Attr.checked checked
            , Html.Events.onClick onToggle
            ]
            []
        , Html.map never icon
        , span [] [ text labelText ]
        ]


providerMenu : Config msg -> List ProviderInfo -> Html msg
providerMenu config providers =
    let
        options =
            Ui.Dropdown.optionWithIcon allProvidersIcon "All providers" ""
                :: List.map
                    (\provider ->
                        Ui.Dropdown.optionWithIcon
                            (providerIcon provider)
                            provider.name
                            provider.id
                    )
                    providers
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
        , attributes = [ class "align-right" ]
        }


allProvidersIcon : Html Never
allProvidersIcon =
    Html.map never (Ui.Icon.view Ui.Icon.Table)


providerIcon : ProviderInfo -> Html Never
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
            if Array.isEmpty config.filtered then
                div [ class "catalog-empty" ]
                    [ Ui.Empty.text "No models match. Clear search or turn off a filter." ]

            else
                case config.layoutTabs.active of
                    Logic.List ->
                        Html.Lazy.lazy6 Table.view
                            config.onCopy
                            config.onHoverCap
                            config.copy.copied
                            config.hoveredCap
                            config.slice
                            config.filtered

                    Logic.Grid ->
                        Html.Lazy.lazy4 Cards.view
                            config.onCopy
                            config.copy.copied
                            config.slice
                            config.filtered
