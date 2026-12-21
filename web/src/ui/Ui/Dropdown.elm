module Ui.Dropdown exposing
    ( Action
    , Choice
    , Config
    , Option
    , Search
    , choiceValue
    , focusSearch
    , measure
    , option
    , optionWithIcon
    , subscriptions
    , typed
    , view
    , withAction
    , withAttributes
    , withCompact
    , withFlip
    , withId
    , withOnSelect
    , withOnToggle
    , withOpen
    , withOptions
    , withSearch
    , withSelected
    , withTrigger
    )

{-| A generic dropdown widget. Pass a list of options (label + value),
the currently selected value, whether the menu is open, and message
constructors for toggling, selecting, and flipping.

Call `measure id` from your update when the dropdown opens to detect
whether the menu should flip above the activator.

Call `subscriptions id open onDismiss` from the parent so a press
outside the widget closes it. (`subscriptions` also serves any other
open overlay whose root carries the given id.)

Pass `Just search` to show a filter field above the options (useful
when the list is long). Filtering is case-insensitive on labels and
optional detail lines.

Pass `Just action` to pin a footer control to the bottom of the menu
(e.g. "Create team" in the sidebar picker).

Set `compact = True` for the dense height used next to table actions
and pagers. Default (`False`) matches toolbar buttons and one-line
inputs.

For typed selections see `typed` — it wraps this widget so hosts stop
translating strings at the boundary.

-}

import Browser.Dom
import Browser.Events
import Html exposing (Attribute, Html, button, div, input, span, text)
import Html.Attributes as Attr exposing (attribute, class, classList, placeholder, type_, value)
import Html.Events exposing (onClick, onInput)
import Json.Decode as Decode exposing (Decoder)
import Task
import Ui.Icon


type alias Option =
    { label : String
    , value : String
    , detail : Maybe String
    , icon : Maybe (Html Never)
    }


{-| An option with no secondary line. Use this for simple lists
(date ranges, roles); set `detail` on the record for a subtitle.
-}
option : String -> String -> Option
option label value =
    { label = label, value = value, detail = Nothing, icon = Nothing }


{-| An option with a small leading icon. -}
optionWithIcon : Html Never -> String -> String -> Option
optionWithIcon icon label value =
    { label = label, value = value, detail = Nothing, icon = Just icon }


{-| Config for the optional search field rendered at the top of the
open menu. The parent owns the query string.
-}
type alias Search msg =
    { query : String
    , placeholder : String
    , onInput : String -> msg
    , onClear : msg
    }


{-| A footer control pinned to the bottom of the open menu.
-}
type alias Action msg =
    { label : String
    , onClick : msg
    }


{-| Dismisses the open menu when the pointer is pressed outside the
dropdown. Pass the same `id` given to `view`. Also works for any
other open overlay that has that id on its root node.
-}
subscriptions : String -> Bool -> msg -> Sub msg
subscriptions dropdownId open onDismiss =
    if open then
        Sub.batch
            [ Browser.Events.onMouseDown (outsideDecoder dropdownId onDismiss)
            , Browser.Events.onKeyDown (escapeDecoder onDismiss)
            ]

    else
        Sub.none


escapeDecoder : msg -> Decoder msg
escapeDecoder onDismiss =
    Decode.field "key" Decode.string
        |> Decode.andThen
            (\key ->
                if key == "Escape" then
                    Decode.succeed onDismiss

                else
                    Decode.fail "not escape"
            )


{-| Succeeds with `onDismiss` when the event target is not inside the
element with `dropdownId`.
-}
outsideDecoder : String -> msg -> Decoder msg
outsideDecoder dropdownId onDismiss =
    Decode.field "target" (isOutside dropdownId)
        |> Decode.andThen
            (\outside ->
                if outside then
                    Decode.succeed onDismiss

                else
                    Decode.fail "inside dropdown"
            )


{-| Walks up from the event target. `False` once we hit `dropdownId`,
`True` if we run out of ancestors.
-}
isOutside : String -> Decoder Bool
isOutside dropdownId =
    Decode.oneOf
        [ Decode.field "id" Decode.string
            |> Decode.andThen
                (\id ->
                    if id == dropdownId then
                        Decode.succeed False

                    else
                        Decode.fail "not this node"
                )
        , Decode.lazy (\_ -> Decode.field "parentNode" (isOutside dropdownId))
        , Decode.succeed True
        ]


{-| Measures the dropdown button and viewport to determine if the
menu should flip above the activator. Pass a message constructor to
wrap the resulting Bool.
-}
measure : (Bool -> msg) -> String -> Cmd msg
measure toMsg dropdownId =
    let
        buttonId =
            dropdownId ++ "-button"

        menuId =
            dropdownId ++ "-menu"
    in
    Task.attempt
        (\result ->
            case result of
                Ok ( button, menu, viewport ) ->
                    let
                        menuHeight : Float
                        menuHeight =
                            menu.element.height

                        buttonTop : Float
                        buttonTop =
                            button.element.y - viewport.viewport.y

                        spaceBelow : Float
                        spaceBelow =
                            viewport.viewport.height
                                - buttonTop
                                - button.element.height

                        shouldFlip : Bool
                        shouldFlip =
                            spaceBelow < menuHeight && buttonTop > menuHeight
                    in
                    toMsg shouldFlip

                Err _ ->
                    toMsg False
        )
        (Task.map3
            (\button menu viewport -> ( button, menu, viewport ))
            (Browser.Dom.getElement buttonId)
            (Browser.Dom.getElement menuId)
            Browser.Dom.getViewport
        )


{-| Focus the menu's filter field, so opening it is enough to start typing.
-}
focusSearch : msg -> String -> Cmd msg
focusSearch fallback dropdownId =
    Browser.Dom.focus (dropdownId ++ "-search")
        |> Task.attempt (always fallback)


{-| Dropdown configuration. `open` and `flip` live in the parent's
model; see the module docs for the `measure`/`subscriptions` dance
that keeps them truthful.
-}
type alias Config msg =
    { options : List Option
    , selected : String
    , trigger : String
    , open : Bool
    , flip : Bool
    , id : String
    , onToggle : msg
    , onSelect : String -> msg
    , search : Maybe (Search msg)
    , action : Maybe (Action msg)
    , compact : Bool
    , triggerIcon : Maybe (Html Never)
    , attributes : List (Attribute msg)
    }


{-| Set the option list.
-}
withOptions : List Option -> Config msg -> Config msg
withOptions options config =
    { config | options = options }


{-| Set the selected value.
-}
withSelected : String -> Config msg -> Config msg
withSelected selected config =
    { config | selected = selected }


{-| Set the trigger's label. Used when nothing is selected — a menu that acts
rather than picks (an "Open in …" handoff) names itself here.
-}
withTrigger : String -> Config msg -> Config msg
withTrigger trigger config =
    { config | trigger = trigger }


{-| Set whether the menu is open (parent-owned state).
-}
withOpen : Bool -> Config msg -> Config msg
withOpen open config =
    { config | open = open }


{-| Set the flip flag (see `measure`).
-}
withFlip : Bool -> Config msg -> Config msg
withFlip flip config =
    { config | flip = flip }


{-| Set the widget id — the anchor `measure`/`subscriptions` key on.
-}
withId : String -> Config msg -> Config msg
withId id config =
    { config | id = id }


{-| Set the toggle message (open/close requests).
-}
withOnToggle : msg -> Config msg -> Config msg
withOnToggle onToggle config =
    { config | onToggle = onToggle }


{-| Set the selection message.
-}
withOnSelect : (String -> msg) -> Config msg -> Config msg
withOnSelect onSelect config =
    { config | onSelect = onSelect }


{-| Add a search field above the options.
-}
withSearch : Search msg -> Config msg -> Config msg
withSearch search config =
    { config | search = Just search }


{-| Pin a footer action control to the bottom of the menu.
-}
withAction : Action msg -> Config msg -> Config msg
withAction action config =
    { config | action = Just action }


{-| Use the dense height (table actions, pagers).
-}
withCompact : Bool -> Config msg -> Config msg
withCompact compact config =
    { config | compact = compact }


{-| Add extra attributes (ids, test selectors, additional handlers).
-}
withAttributes : List (Attribute msg) -> Config msg -> Config msg
withAttributes attributes config =
    { config | attributes = config.attributes ++ attributes }


{-| Render the dropdown.
-}
view : Config msg -> Html msg
view config =
    let
        selectedOption =
            config.options
                |> List.filter (\o -> o.value == config.selected)
                |> List.head

        selectedLabel =
            selectedOption
                |> Maybe.map .label
                |> Maybe.withDefault
                    (if String.isEmpty config.trigger then
                        "Select…"

                     else
                        config.trigger
                    )

        selectedDetail =
            selectedOption
                |> Maybe.andThen .detail

        query =
            config.search
                |> Maybe.map .query
                |> Maybe.withDefault ""

        filtered =
            if String.isEmpty (String.trim query) then
                config.options

            else
                let
                    needle =
                        String.toLower (String.trim query)
                in
                List.filter (matchesQuery needle) config.options

        hasAction =
            case config.action of
                Just _ ->
                    True

                Nothing ->
                    False
    in
    div
        ([ Attr.id config.id
         , classList
            [ ( "dropdown", True )
            , ( "open", config.open )
            , ( "flip", config.flip )
            , ( "compact", config.compact )
            ]
         ]
            ++ config.attributes
        )
        [ button
            [ Attr.id (config.id ++ "-button")
            , onClick config.onToggle
            , attribute "aria-haspopup" "true"
            , attribute "aria-label" selectedLabel
            , attribute "aria-expanded"
                (if config.open then
                    "true"

                 else
                    "false"
                )
            ]
            (case config.triggerIcon of
                Just icon ->
                    [ span [ class "trigger-icon" ] [ Html.map never icon ] ]

                Nothing ->
                    [ span [ class "copy" ] (labelNodes selectedLabel selectedDetail)
                    , Ui.Icon.view Ui.Icon.Chevron
                    ]
            )
        , div
            [ class "menu"
            , Attr.id (config.id ++ "-menu")
            ]
            (searchNodes config.id config.search
                ++ [ div [ class "menu-list" ]
                        (optionNodes filtered config.onSelect query hasAction config.selected)
                   ]
                ++ actionNodes config.action
            )
        ]


{-| True when the query matches the option label or detail.
-}
matchesQuery : String -> Option -> Bool
matchesQuery needle o =
    String.contains needle (String.toLower o.label)
        || String.contains needle (String.toLower (Maybe.withDefault "" o.detail))


{-| Renders the optional search field at the top of the open menu.
-}
searchNodes : String -> Maybe (Search msg) -> List (Html msg)
searchNodes dropdownId maybeSearch =
    case maybeSearch of
        Nothing ->
            []

        Just cfg ->
            let
                hasText =
                    not (String.isEmpty cfg.query)
            in
            [ div [ class "search" ]
                [ input
                    [ Attr.id (dropdownId ++ "-search")
                    , type_ "search"
                    , class "query"
                    , placeholder cfg.placeholder
                    , value cfg.query
                    , onInput cfg.onInput
                    ]
                    []
                , button
                    [ classList [ ( "clear", True ), ( "visible", hasText ) ]
                    , type_ "button"
                    , onClick cfg.onClear
                    , attribute "aria-label" "Clear search"
                    , attribute "tabindex"
                        (if hasText then
                            "0"

                         else
                            "-1"
                        )
                    ]
                    [ Ui.Icon.view Ui.Icon.Clear ]
                ]
            ]


optionNodes : List Option -> (String -> msg) -> String -> Bool -> String -> List (Html msg)
optionNodes options onSelect query hasAction selectedValue =
    if List.isEmpty options then
        if hasAction && String.isEmpty (String.trim query) then
            []

        else
            [ div [ class "empty" ] [ text "No matches" ] ]

    else
        List.map
            (\opt ->
                button
                    [ classList
                        [ ( "option", True )
                        , ( "current", opt.value == selectedValue )
                        ]
                    , type_ "button"
                    , attribute "aria-current"
                        (if opt.value == selectedValue then
                            "true"

                         else
                            "false"
                        )
                    , onClick (onSelect opt.value)
                    ]
                    (optionRow opt)
            )
            options


optionRow : Option -> List (Html msg)
optionRow opt =
    [ span [ class "option-row" ]
        (optionIcon opt.icon
            ++ [ span [ class "option-copy" ] (labelNodes opt.label opt.detail) ]
        )
    ]


optionIcon : Maybe (Html Never) -> List (Html msg)
optionIcon maybeIcon =
    case maybeIcon of
        Just icon ->
            [ span [ class "option-icon", attribute "aria-hidden" "true" ]
                [ Html.map never icon ]
            ]

        Nothing ->
            []


{-| Renders the optional footer action at the bottom of the menu.
-}
actionNodes : Maybe (Action msg) -> List (Html msg)
actionNodes maybeAction =
    case maybeAction of
        Nothing ->
            []

        Just cfg ->
            [ button
                [ class "action"
                , type_ "button"
                , onClick cfg.onClick
                ]
                [ span [ class "plus", attribute "aria-hidden" "true" ] [ text "+" ]
                , text cfg.label
                ]
            ]


{-| Label plus an optional detail line, used by both the activator
and each menu option.
-}
labelNodes : String -> Maybe String -> List (Html msg)
labelNodes label maybeDetail =
    span [ class "label" ] [ text label ]
        :: (case maybeDetail of
                Just detail ->
                    [ span [ class "detail" ] [ text detail ] ]

                Nothing ->
                    []
           )



-- Typed wrapper


{-| One entry in a typed dropdown: the label shown, the string the
widget talks in, and the typed value it selects. The widget speaks
strings; this translates at that boundary so hosts never parse.
-}
type alias Choice a =
    { label : String
    , value : String
    , item : a
    }


{-| The typed dropdown's configuration: the same shape as `view`'s,
but options and selection are typed and `onSelect` hands back the
chosen item. The `fallback` is returned only if the incoming selected
string matches no choice — unreachable when the string round-trips
from `choiceValue`, but Elm demands a total function.
-}
typed :
    { choices : List (Choice a)
    , selected : a
    , fallback : a
    , trigger : String
    , open : Bool
    , flip : Bool
    , id : String
    , onToggle : msg
    , onSelect : a -> msg
    , search : Maybe (Search msg)
    , action : Maybe (Action msg)
    , compact : Bool
    , triggerIcon : Maybe (Html Never)
    , attributes : List (Attribute msg)
    }
    -> Html msg
typed config =
    let
        optionOf choice =
            { label = choice.label
            , value = choice.value
            , detail = Nothing
            , icon = Nothing
            }

        selectedValue =
            choiceValue config.choices config.selected

        onSelect value =
            onSelectHelp config.choices config.fallback value config.onSelect
    in
    view
        { options = List.map optionOf config.choices
        , selected = selectedValue
        , trigger = config.trigger
        , open = config.open
        , flip = config.flip
        , id = config.id
        , onToggle = config.onToggle
        , onSelect = onSelect
        , search = config.search
        , action = config.action
        , compact = config.compact
        , triggerIcon = config.triggerIcon
        , attributes = config.attributes
        }


{-| The string value of a typed choice; "" when the item is absent.
-}
choiceValue : List (Choice a) -> a -> String
choiceValue choices item =
    choices
        |> List.filter (\c -> c.item == item)
        |> List.map .value
        |> List.head
        |> Maybe.withDefault ""


{-| Unreachable fallback: every value comes from our own choice list.
-}
onSelectHelp :
    List (Choice a)
    -> a
    -> String
    -> (a -> msg)
    -> msg
onSelectHelp choices fallback value onSelect =
    choices
        |> List.filter (\c -> c.value == value)
        |> List.map .item
        |> List.head
        |> Maybe.withDefault fallback
        |> onSelect
