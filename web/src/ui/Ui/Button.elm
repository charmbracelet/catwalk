module Ui.Button exposing
    ( Config
    , Size(..)
    , Variant(..)
    , view
    , viewLink
    , withAttributes
    , withBusy
    , withDisabled
    , withIcon
    , withLabel
    , withOnClick
    , withSize
    , withVariant
    , withWide
    )

{-| The button. Five variants, three sizes, and a busy state; the
class names the house stylesheet styles are an implementation detail.

Variants follow one rule: `primary` for the main action, `secondary`
for supporting actions, `ghost` for low emphasis, `danger` for
destructive (quiet until hovered), `dangerSolid` for destructive
confirmation buttons.

    Ui.Button.view
        (Ui.Button.withOnClick Save
            { label = "Save"
            , variant = Ui.Button.Primary
            , size = Ui.Button.Regular
            , wide = False
            , disabled = False
            , busy = Nothing
            , attributes = []
            }
        )

-}

import Html exposing (Attribute, Html, button, text)
import Html.Attributes
import Html.Events


{-| The button's color family.
-}
type Variant
    = Primary
    | Secondary
    | Ghost
    | Danger
    | DangerSolid


{-| The control height. `Regular` matches toolbar controls, `Compact`
is the dense size used in tables, pagers, and in-row editors, and `Xs`
sits beside body copy (the profile's Edit button).
-}
type Size
    = Regular
    | Compact
    | Xs


{-| Button configuration.
-}
type alias Config msg =
    { label : String
    , variant : Variant
    , size : Size
    , wide : Bool
    , disabled : Bool
    , busy : Maybe String
    , icon : Maybe (Html Never)
    , onClick : msg
    , attributes : List (Attribute msg)
    }


{-| Set the leading glyph. The icon is `Html Never`: a glyph, not a
second action.
-}
withIcon : Html Never -> Config msg -> Config msg
withIcon icon config =
    { config | icon = Just icon }


{-| Set the label.
-}
withLabel : String -> Config msg -> Config msg
withLabel label config =
    { config | label = label }


{-| Set the color variant.
-}
withVariant : Variant -> Config msg -> Config msg
withVariant variant config =
    { config | variant = variant }


{-| Set the control height.
-}
withSize : Size -> Config msg -> Config msg
withSize size config =
    { config | size = size }


{-| Stretch to fill the row (checkout buttons, empty-card CTAs).
-}
withWide : Bool -> Config msg -> Config msg
withWide value config =
    { config | wide = value }


{-| Disable the button.
-}
withDisabled : Bool -> Config msg -> Config msg
withDisabled value config =
    { config | disabled = value }


{-| Swap the label for working copy ("Saving…") while the action is in
flight. The button also disables while busy.
-}
withBusy : String -> Config msg -> Config msg
withBusy label config =
    { config | busy = Just label }


{-| Set the click message.
-}
withOnClick : msg -> Config msg -> Config msg
withOnClick msg config =
    { config | onClick = msg }


{-| Add extra attributes (ids, test selectors, additional handlers).
-}
withAttributes : List (Attribute msg) -> Config msg -> Config msg
withAttributes attrs config =
    { config | attributes = attrs }


{-| Render a button-styled **anchor** — CTAs that navigate. Links
carry no `onClick` (an anchor's message is the navigation itself), so
the config is a plain record without one. Disabled links get
`aria-disabled` (an anchor can't be truly disabled).
-}
viewLink :
    { label : String
    , variant : Variant
    , size : Size
    , wide : Bool
    , disabled : Bool
    , icon : Maybe (Html Never)
    , attributes : List (Attribute msg)
    }
    -> String
    -> Html msg
viewLink config href =
    let
        sizeAttrs =
            sizeClass config.size
                |> Maybe.map (\cls -> [ ( cls, True ) ])
                |> Maybe.withDefault []

        disabledAttrs =
            if config.disabled then
                [ Html.Attributes.attribute "aria-disabled" "true" ]

            else
                []

        wideAttrs =
            if config.wide then
                [ ( "wide", True ) ]

            else
                []
    in
    Html.a
        ([ Html.Attributes.classList
            (( variantClass config.variant, True ) :: (sizeAttrs ++ wideAttrs))
         , Html.Attributes.href href
         ]
            ++ disabledAttrs
            ++ config.attributes
        )
        (Maybe.map (Html.map never) config.icon
            |> Maybe.map List.singleton
            |> Maybe.withDefault []
            |> (\icon -> icon ++ [ text config.label ])
            |> List.map identity
        )


variantClass : Variant -> String
variantClass variant =
    case variant of
        Primary ->
            "primary"

        Secondary ->
            "secondary"

        Ghost ->
            "ghost"

        Danger ->
            "danger"

        DangerSolid ->
            "danger solid"


sizeClass : Size -> Maybe String
sizeClass size =
    case size of
        Regular ->
            Nothing

        Compact ->
            Just "compact"

        Xs ->
            Just "xs"


{-| Render the button.
-}
view : Config msg -> Html msg
view config =
    let
        label =
            case config.busy of
                Just busyLabel ->
                    busyLabel

                Nothing ->
                    config.label

        sizeAttrs =
            sizeClass config.size
                |> Maybe.map (\cls -> [ ( cls, True ) ])
                |> Maybe.withDefault []
    in
    button
        ([ Html.Attributes.classList
            (( variantClass config.variant, True ) :: sizeAttrs)
         , Html.Attributes.disabled (config.disabled || config.busy /= Nothing)
         , Html.Attributes.type_ "button"
         , Html.Events.onClick config.onClick
         ]
            ++ config.attributes
        )
        (Maybe.map (Html.map never) config.icon
            |> Maybe.map List.singleton
            |> Maybe.withDefault []
            |> (\icon -> icon ++ [ text label ])
        )
