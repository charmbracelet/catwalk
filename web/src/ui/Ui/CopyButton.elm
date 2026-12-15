module Ui.CopyButton exposing (Model, Msg, init, update, view)

{-| The copy-to-clipboard button: a bare icon that swaps to a check for
the moment the copy lands, tinted julep. The clipboard write itself
stays outside Elm — wire `Msg` to a host port (see `update`) and the
button owns the copied feedback.

Host wiring in the reference app:

    type Msg
        = CopyMsg Ui.CopyButton.Msg
        | ...

    port copyToClipboard : String -> Cmd msg

    update msg model =
        case msg of
            CopyMsg subMsg ->
                let
                    ( copyModel, maybeText ) =
                        Ui.CopyButton.update subMsg model.copyModel
                in
                ( { model | copyModel = copyModel }
                , Cmd.batch
                    [ maybeText
                        |> Maybe.map copyToClipboard
                        |> Maybe.withDefault Cmd.none
                        |> Cmd.map (always CopyMsg)
                    , Cmd.map CopyMsg (copyCmd copyModel)
                    ]
                )

-}

import Html exposing (Attribute, Html, button)
import Html.Attributes
import Html.Events
import Process
import Task
import Ui.Icon


{-| The copied flash's lifetime, in milliseconds.
-}
copiedFlashMs : Int
copiedFlashMs =
    1200


{-| The text whose copy is still flashing; `Nothing` at rest. Keyed by
text so one model can drive every copy button on a page: clicking one
block's control never flashes its neighbours.
-}
type alias Model =
    { copied : Maybe String }


{-| A resting button.
-}
init : Model
init =
    { copied = Nothing }


{-| `Copy text` copies; the second field is the text to hand to the
host port. `Reset text` ends that text's flash.
-}
type Msg
    = Copy String
    | Reset String


{-| Advance the copied state. The `Cmd` schedules the flash's end;
fire the returned text through your clipboard port yourself.
-}
update : Msg -> Model -> ( Model, Maybe String, Cmd Msg )
update msg model =
    case msg of
        Copy text ->
            ( { model | copied = Just text }
            , Just text
            , Process.sleep (toFloat copiedFlashMs)
                |> Task.perform (always (Reset text))
            )

        Reset text ->
            if model.copied == Just text then
                ( { model | copied = Nothing }, Nothing, Cmd.none )

            else
                ( model, Nothing, Cmd.none )


{-| Render the button. `text` is what a click copies; `label` is the
resting tooltip/aria-label. The copied state's label is handled for
you.
-}
view :
    { text : String
    , label : String
    , attributes : List (Attribute Msg)
    }
    -> Model
    -> Html Msg
view config model =
    let
        copied =
            model.copied == Just config.text
    in
    button
        ([ Html.Attributes.classList
            [ ( "copy", True )
            , ( "done", copied )
            ]
         , Html.Attributes.type_ "button"
         , Html.Attributes.title
            (if copied then
                "Copied"

             else
                config.label
            )
         , Html.Attributes.attribute "aria-label"
            (if copied then
                "Copied"

             else
                config.label
            )
         , Html.Events.onClick (Copy config.text)
         ]
            ++ config.attributes
        )
        [ if copied then
            Ui.Icon.view Ui.Icon.Check

          else
            Ui.Icon.view Ui.Icon.Copy
        ]
