module Main exposing (main)

import Browser
import Browser.Dom as Dom
import Browser.Events
import Data.Catalog as Catalog
import Dict exposing (Dict)
import Html exposing (Html)
import Json.Decode as Decode
import Logic
import Ports
import Task
import Ui.CopyButton
import Ui.Dropdown
import Ui.Tabs
import View.Page


main : Program Flags Model Msg
main =
    Browser.element
        { init = init
        , update = update
        , view = view
        , subscriptions = subscriptions
        }


type alias Flags =
    { theme : String
    , logos : List Logo
    , catalog : Decode.Value
    }


type alias Logo =
    { id : String
    , url : String
    }


type alias Model =
    { logos : Dict String String
    , catalog : Catalog.Remote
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
    }


type Msg
    = QueryChanged String
    | ClearQuery
    | ToggleProviderMenu
    | SelectProvider String
    | ProviderSearch String
    | ClearProviderSearch
    | CloseProviderMenu
    | ProviderFlip Bool
    | ToggleVision
    | ToggleAudio
    | ToggleReasoning
    | SortTabsMsg (Ui.Tabs.Msg Logic.Sort)
    | LayoutTabsMsg (Ui.Tabs.Msg Logic.Layout)
    | ThemeTabsMsg (Ui.Tabs.Msg Logic.Theme)
    | CopyMsg Ui.CopyButton.Msg
    | DismissBanner
    | IncomingFind String
    | FindQueryChanged String
    | ClearFind
    | FindNext
    | FindPrev
    | ToggleFindCase
    | ToggleFindWord
    | CloseFind
    | GotScroll { y : Float, width : Float, height : Float, catalogTop : Float, sticky : Float, tableY : Float, tableH : Float }
    | NoOp


init : Flags -> ( Model, Cmd Msg )
init flags =
    let
        theme =
            Logic.themeFromFlag flags.theme

        catalog =
            case Decode.decodeValue Catalog.decoder flags.catalog of
                Ok providers ->
                    Catalog.Loaded providers

                Err _ ->
                    Catalog.Failed "Unable to read the catalog."

        model =
            { logos =
                flags.logos
                    |> List.map (\logo -> ( logo.id, logo.url ))
                    |> Dict.fromList
            , catalog = catalog
            , query = ""
            , provider = ""
            , providerOpen = False
            , providerFlip = False
            , providerSearch = ""
            , vision = False
            , audio = False
            , reasoning = False
            , sortTabs = Ui.Tabs.init "sort-tabs" 0 Logic.Default
            , layoutTabs = Ui.Tabs.init "layout-tabs" 0 Logic.List
            , themeTabs = Ui.Tabs.init "theme-tabs" (Logic.themeIndex theme) theme
            , copy = Ui.CopyButton.init
            , bannerDismissed = False
            , findOpen = False
            , findQuery = ""
            , findIndex = 0
            , findCase = False
            , findWord = False
            , scrollTop = 0
            , viewport = { width = 0, height = 0 }
            , tableY = 0
            , tableH = 0
            , catalogTop = 0
            , sticky = 0
            }
    in
    ( model, Cmd.none )


update : Msg -> Model -> ( Model, Cmd Msg )
update msg model =
    case msg of
        QueryChanged query ->
            ( { model | query = query }, Cmd.none )

        ClearQuery ->
            ( { model | query = "" }, Cmd.none )

        ToggleProviderMenu ->
            let
                open =
                    not model.providerOpen
            in
            ( { model | providerOpen = open }
            , if open then
                Ui.Dropdown.measure ProviderFlip "provider-menu"

              else
                Cmd.none
            )

        SelectProvider provider ->
            ( { model | provider = provider, providerOpen = False, providerSearch = "" }, Cmd.none )

        ProviderSearch query ->
            ( { model | providerSearch = query }, Cmd.none )

        ClearProviderSearch ->
            ( { model | providerSearch = "" }, Cmd.none )

        CloseProviderMenu ->
            ( { model | providerOpen = False }, Cmd.none )

        ProviderFlip flip ->
            ( { model | providerFlip = flip }, Cmd.none )

        ToggleVision ->
            ( { model | vision = not model.vision }, Cmd.none )

        ToggleAudio ->
            ( { model | audio = not model.audio }, Cmd.none )

        ToggleReasoning ->
            ( { model | reasoning = not model.reasoning }, Cmd.none )

        SortTabsMsg sub ->
            let
                ( tabs, cmd ) =
                    Ui.Tabs.update sub model.sortTabs
            in
            ( { model | sortTabs = tabs }, Cmd.map SortTabsMsg cmd )

        LayoutTabsMsg sub ->
            let
                ( tabs, cmd ) =
                    Ui.Tabs.update sub model.layoutTabs
            in
            ( { model | layoutTabs = tabs }, Cmd.map LayoutTabsMsg cmd )

        ThemeTabsMsg sub ->
            let
                ( tabs, cmd ) =
                    Ui.Tabs.update sub model.themeTabs

                save =
                    if tabs.active /= model.themeTabs.active then
                        Ports.saveTheme (Logic.themeToString tabs.active)

                    else
                        Cmd.none
            in
            ( { model | themeTabs = tabs }
            , Cmd.batch [ Cmd.map ThemeTabsMsg cmd, save ]
            )

        CopyMsg sub ->
            let
                ( copy, maybeText, cmd ) =
                    Ui.CopyButton.update sub model.copy
            in
            ( { model | copy = copy }
            , Cmd.batch
                [ Cmd.map CopyMsg cmd
                , maybeText
                    |> Maybe.map Ports.copyToClipboard
                    |> Maybe.withDefault Cmd.none
                ]
            )

        DismissBanner ->
            ( { model | bannerDismissed = True }, Cmd.none )

        IncomingFind action ->
            case action of
                "open" ->
                    openFind model

                "next" ->
                    stepFind 1 model

                "prev" ->
                    stepFind -1 model

                _ ->
                    ( model, Cmd.none )

        FindQueryChanged query ->
            jumpToFind { model | findQuery = query, findIndex = 0 }

        ClearFind ->
            ( { model | findQuery = "", findIndex = 0 }, Cmd.none )

        FindNext ->
            stepFind 1 model

        FindPrev ->
            stepFind -1 model

        ToggleFindCase ->
            jumpToFind { model | findCase = not model.findCase, findIndex = 0 }

        ToggleFindWord ->
            jumpToFind { model | findWord = not model.findWord, findIndex = 0 }

        CloseFind ->
            ( { model | findOpen = False }, Cmd.none )

        GotScroll s ->
            ( { model
                | scrollTop = s.y
                , viewport = { width = s.width, height = s.height }
                , tableY = s.tableY
                , tableH = s.tableH
                , catalogTop = s.catalogTop
                , sticky = s.sticky
              }
            , Cmd.none
            )

        NoOp ->
            ( model, Cmd.none )


subscriptions : Model -> Sub Msg
subscriptions model =
    Sub.batch
        [ Sub.map SortTabsMsg (Ui.Tabs.subscriptions True model.sortTabs)
        , Sub.map LayoutTabsMsg (Ui.Tabs.subscriptions True model.layoutTabs)
        , Sub.map ThemeTabsMsg (Ui.Tabs.subscriptions True model.themeTabs)
        , Ui.Dropdown.subscriptions "provider-menu" model.providerOpen CloseProviderMenu
        , Ports.incomingFind IncomingFind
        , Ports.incomingScroll GotScroll
        , if model.findOpen then
            Browser.Events.onKeyDown (escapeDecoder model)

          else
            Sub.none
        ]


escapeDecoder : Model -> Decode.Decoder Msg
escapeDecoder model =
    Decode.field "key" Decode.string
        |> Decode.andThen
            (\key ->
                if key /= "Escape" then
                    Decode.fail "not escape"

                else if model.findOpen then
                    Decode.succeed CloseFind

                else
                    Decode.fail "nothing to close"
            )


focusFind : Cmd Msg
focusFind =
    Dom.focus "catalog-find"
        |> Task.attempt (always NoOp)


openFind : Model -> ( Model, Cmd Msg )
openFind model =
    let
        next =
            { model | findOpen = True }

        ( jumped, scrollCmd ) =
            jumpToFind next
    in
    ( jumped, Cmd.batch [ focusFind, scrollCmd ] )


stepFind : Int -> Model -> ( Model, Cmd Msg )
stepFind delta model =
    let
        opened =
            { model | findOpen = True }

        matches =
            Logic.findMatches (findOptions opened) opened.findQuery (visibleEntries opened)

        n =
            List.length matches

        idx =
            if n == 0 then
                0

            else if not model.findOpen then
                clampIndex n model.findIndex

            else
                clampIndex n (model.findIndex + delta)

        focus =
            if model.findOpen then
                Cmd.none

            else
                focusFind

        ( jumped, scrollCmd ) =
            jumpToFind { opened | findIndex = idx }
    in
    ( jumped, Cmd.batch [ focus, scrollCmd ] )


jumpToFind : Model -> ( Model, Cmd Msg )
jumpToFind model =
    let
        entries =
            visibleEntries model

        matches =
            Logic.findMatches (findOptions model) model.findQuery entries
    in
    case List.head (List.drop model.findIndex matches) of
        Nothing ->
            ( model, Cmd.none )

        Just itemIndex ->
            let
                local =
                    max 0 (model.scrollTop + model.sticky - model.catalogTop)

                target =
                    Logic.scrollTarget model.layoutTabs.active model.viewport local itemIndex

                y =
                    max 0 (model.catalogTop - model.sticky + target)
            in
            if y == model.scrollTop then
                ( model, Cmd.none )

            else
                ( { model | scrollTop = y }
                , Dom.setViewport 0 y
                    |> Task.attempt (always NoOp)
                )


findOptions : Model -> Logic.FindOptions
findOptions model =
    { caseSensitive = model.findCase
    , wholeWord = model.findWord
    }


clampIndex : Int -> Int -> Int
clampIndex n i =
    if n <= 0 then
        0

    else
        modBy n (i + n)


visibleEntries : Model -> List Catalog.Entry
visibleEntries model =
    case model.catalog of
        Catalog.Loaded providers ->
            Catalog.flatten providers
                |> Logic.filter
                    { query = model.query
                    , provider = model.provider
                    , vision = model.vision
                    , audio = model.audio
                    , reasoning = model.reasoning
                    }
                |> Logic.sortEntries model.sortTabs.active

        Catalog.Failed _ ->
            []


view : Model -> Html Msg
view model =
    View.Page.view
        { logos = model.logos
        , query = model.query
        , provider = model.provider
        , providerOpen = model.providerOpen
        , providerFlip = model.providerFlip
        , providerSearch = model.providerSearch
        , vision = model.vision
        , audio = model.audio
        , reasoning = model.reasoning
        , sortTabs = model.sortTabs
        , layoutTabs = model.layoutTabs
        , themeTabs = model.themeTabs
        , copy = model.copy
        , catalog = model.catalog
        , bannerDismissed = model.bannerDismissed
        , findOpen = model.findOpen
        , findQuery = model.findQuery
        , findIndex = model.findIndex
        , findCase = model.findCase
        , findWord = model.findWord
        , scrollTop = model.scrollTop
        , viewport = model.viewport
        , tableY = model.tableY
        , tableH = model.tableH
        , catalogTop = model.catalogTop
        , sticky = model.sticky
        , onQuery = QueryChanged
        , onClearQuery = ClearQuery
        , onToggleProvider = ToggleProviderMenu
        , onSelectProvider = SelectProvider
        , onProviderSearch = ProviderSearch
        , onClearProviderSearch = ClearProviderSearch
        , onToggleVision = ToggleVision
        , onToggleAudio = ToggleAudio
        , onToggleReasoning = ToggleReasoning
        , onSortTabs = SortTabsMsg
        , onLayoutTabs = LayoutTabsMsg
        , onThemeTabs = ThemeTabsMsg
        , onCopy = CopyMsg
        , onDismissBanner = DismissBanner
        , onFindQuery = FindQueryChanged
        , onClearFind = ClearFind
        , onFindNext = FindNext
        , onFindPrev = FindPrev
        , onToggleFindCase = ToggleFindCase
        , onToggleFindWord = ToggleFindWord
        , onCloseFind = CloseFind
        , onNoOp = NoOp
        }
