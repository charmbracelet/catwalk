module Ui.Tabs exposing
    ( Choice
    , Model
    , Msg(..)
    , Size(..)
    , init
    , subscriptions
    , update
    , view
    )

{-| The segmented tab switcher, with the sliding thumb: a raised,
rounded pill that glides from the outgoing tab to the selected one.

The component owns the active value and measures the tab buttons to
place the thumb, so widths can stay natural (labels of different
lengths). Until the first measurement lands the thumb is hidden and
the active button paints its own background — the pre-slide look.

    type Msg
        = TabsMsg Ui.Tabs.Msg

    model =
        { tabs = Ui.Tabs.init "demo-tabs" "keys" }

    Ui.Tabs.view
        { choices =
            [ { label = "Keys", icon = Nothing, value = "keys" }
            , { label = "Setup Guide", icon = Nothing, value = "setup" }
            ]
        , size = Ui.Tabs.Regular
        , attributes = []
        }
        model.tabs

Read the selected value from `model.tabs.active`. The component
measures itself on the frame after mount and again whenever the
viewport resizes; re-measure on any other container resize by sending
`Measure`.

A switcher that measures as zero-size (`display: none`, as the header
copies are on a phone) is not measured: it keeps the fallback fill,
stops the frame retry so it does not spin while hidden, and picks the
thumb up on the next resize that shows it.

-}

import Browser.Dom
import Browser.Events
import Html exposing (Attribute, Html, button, div)
import Html.Attributes
import Html.Events
import Task



-- MODEL


{-| The switcher's state: the selected value, its index, the
measured thumb position (x relative to the track, w the active
button's width), and whether the last measurement found the switcher
hidden (zero-size), which parks the frame retry until a resize.
-}
type alias Model value =
    { id : String
    , active : value
    , activeIndex : Int
    , thumb : Maybe { x : Float, w : Float }
    , hidden : Bool
    }


{-| Create the model. The id must be unique per page instance — the
measurement tasks target elements by it. `activeIndex` is the
position of `active` in the choices list (the component can't see the
choices, so the host tells it where the selection starts).
-}
init : String -> Int -> value -> Model value
init id activeIndex active =
    { id = id
    , active = active
    , activeIndex = activeIndex
    , thumb = Nothing
    , hidden = False
    }



-- MSG


{-| Internal messages; the host maps them wholesale. `Measure`
re-runs the thumb measurement (host's call on container resize).
-}
type Msg value
    = Select Int value
    | Measured Int (Result Browser.Dom.Error ( Float, Float ))
    | Measure



-- UPDATE


{-| While the thumb is unmeasured AND the view is mounted, listen to
animation frames and retry the measurement, so the thumb is in place
before the first interaction and the very first click already slides.
Pass `mounted = False` for switchers that are not on the rendered
page — otherwise the frame retry would spin on elements that don't
exist. Once measured, or once found hidden, the frame retry goes
quiet; a mounted switcher still re-measures on every viewport resize,
which is what brings a hidden one back (and keeps a visible one's
thumb on its button when the layout reflows).
-}
subscriptions : Bool -> Model value -> Sub (Msg value)
subscriptions mounted model =
    if not mounted then
        Sub.none

    else if model.thumb == Nothing && not model.hidden then
        Sub.batch
            [ Browser.Events.onAnimationFrame (always Measure)
            , Browser.Events.onResize (\_ _ -> Measure)
            ]

    else
        Browser.Events.onResize (\_ _ -> Measure)


{-| Advance the selection and re-measure the thumb.
-}
update : Msg value -> Model value -> ( Model value, Cmd (Msg value) )
update msg model =
    case msg of
        Select index value ->
            ( { model | active = value, activeIndex = index }
            , Task.attempt (Measured index) (measure model.id index)
            )

        Measured index (Ok ( x, w )) ->
            if index /= model.activeIndex then
                ( model, Cmd.none )

            else if w <= 0 then
                -- A hidden switcher measures 0×0. Keeping that as the
                -- thumb would mark it measured with nothing to paint,
                -- leaving the active label in salt on the bare track.
                ( { model | thumb = Nothing, hidden = True }, Cmd.none )

            else
                ( { model | thumb = Just { x = x, w = w }, hidden = False }, Cmd.none )

        Measured _ (Err _) ->
            ( model, Cmd.none )

        Measure ->
            ( model
            , Task.attempt (Measured model.activeIndex) (measure model.id model.activeIndex)
            )


{-| Measure the track and the active button; resolve to the button's
x relative to the track and its width.
-}
measure : String -> Int -> Task.Task Browser.Dom.Error ( Float, Float )
measure id index =
    let
        buttonId =
            id ++ "-" ++ String.fromInt index
    in
    Task.map2
        (\track button ->
            ( button.element.x - track.element.x
            , button.element.width
            )
        )
        (Browser.Dom.getElement id)
        (Browser.Dom.getElement buttonId)



-- VIEW


{-| One selectable segment: a text label, an optional leading icon, and
a value the parent owns. Icon-only tabs pass an empty label. Icons are
`Html Never` — glyphs carry no messages of their own.
-}
type alias Choice value =
    { label : String
    , icon : Maybe (Html Never)
    , value : value
    }


{-| The control height. `Regular` matches toolbar controls; `Compact`
is the dense switcher used next to compact controls and tables;
`Underline` drops the pill for a bare text row whose selection is a
two-pixel underline — the style card groups and page-level section
switchers use.
-}
type Size
    = Regular
    | Compact
    | Underline


{-| Render the switcher. The active value comes from the model; the
thumb slides between the measured positions.
-}
view :
    { choices : List (Choice value)
    , size : Size
    , attributes : List (Attribute (Msg value))
    }
    -> Model value
    -> Html (Msg value)
view config model =
    let
        sizeClass =
            case config.size of
                Regular ->
                    []

                Compact ->
                    [ ( "compact", True ) ]

                Underline ->
                    [ ( "underline", True ) ]

        thumb =
            case model.thumb of
                Just { x, w } ->
                    [ div
                        [ Html.Attributes.class "thumb"
                        , Html.Attributes.style "transform" ("translateX(" ++ String.fromFloat x ++ "px)")
                        , Html.Attributes.style "width" (String.fromFloat w ++ "px")
                        ]
                        []
                    ]

                Nothing ->
                    []

        button_ index choice =
            button
                ([ Html.Attributes.classList [ ( "active", choice.value == model.active ) ]
                 , Html.Attributes.id (model.id ++ "-" ++ String.fromInt index)
                 , Html.Attributes.type_ "button"
                 , Html.Attributes.attribute "role" "tab"
                 , Html.Attributes.attribute "aria-selected"
                    (if choice.value == model.active then
                        "true"

                     else
                        "false"
                    )
                 , Html.Events.onClick (Select index choice.value)
                 ]
                    ++ iconLabel choice
                )
                (case choice.icon of
                    Just icon ->
                        [ Html.map never icon ]

                    Nothing ->
                        [ Html.text choice.label ]
                )

        iconLabel choice =
            case choice.icon of
                Just _ ->
                    if choice.label == "" then
                        []

                    else
                        [ Html.Attributes.attribute "aria-label" choice.label ]

                Nothing ->
                    []
    in
    div
        ([ Html.Attributes.classList
            (( "tabs", True )
                :: ( "measured", model.thumb /= Nothing )
                :: sizeClass
            )
         , Html.Attributes.id model.id
         , Html.Attributes.attribute "role" "tablist"
         ]
            ++ config.attributes
        )
        (thumb ++ List.indexedMap button_ config.choices)
